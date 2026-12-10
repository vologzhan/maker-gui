import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { entity } from '../api/controller/entity'
import { service } from '../api/controller/service'
import { HttpError } from '../api/http'
import type { TreeController, TreeEndpoint, TreeService } from '../api/response/tree'
import { controllerUpdate, endpointUpdate } from './panel/requests'
import { addLabel, type ItemKind } from './labels'
import { m2mDialog } from './m2mDialog.svelte'
import { treeStore } from './state.svelte'
import { resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

/** Что создаётся: service — сервис; остальное — элемент внутри anchor. */
export type CreateKind = Extract<ItemKind, 'service' | 'controller' | 'entity' | 'endpoint'>

export type MenuItem =
  | { label: string; op: 'createService'; template: string }
  | { label: string; op: 'create'; kind: CreateKind; anchor: TreeNode; m2m?: boolean }
  | { label: string; op: 'rename'; node: TreeNode }
  | { label: string; op: 'delete'; node: TreeNode }
  | { label: string; op: 'migrate'; node: TreeNode }

/** Разделы, в которых создаётся элемент: пункт меню раздела и плюс в его заголовке (FAQ 8, 13). */
const SECTION_CREATE: Partial<Record<NodeKind, CreateKind>> = {
  controllers: 'controller',
  entities: 'entity',
}

export type CreateItem = Extract<MenuItem, { op: 'create' | 'createService' }>
/** Создание узла внутри якоря (без createService). */
export type CreateAction = Extract<MenuItem, { op: 'create' }>

function createItem(kind: CreateKind, anchor: TreeNode): CreateAction {
  return { label: addLabel(kind), op: 'create', kind, anchor }
}

/** Сервис, в шаблоне которого есть миграции: только там есть `make migrate-up` (FAQ 27). */
function hasMigrations(node: TreeNode): boolean {
  return node.kind === 'service' && (node.data as TreeService | null)?.has_migrations === true
}

/** Пункты меню узла (FAQ 2, 8, 9, 15, 19): раздел — только создание своего вида, фиксированный сервис — пусто. */
export function menuItems(node: TreeNode): MenuItem[] {
  if (node.menu === 'none') return []
  if (node.menu === 'section') {
    const kind = SECTION_CREATE[node.kind]
    if (!kind) return []
    // раздел таблиц: и обычная таблица, и many-to-many (FAQ 56)
    return node.kind === 'entities' ? [createItem(kind, node), m2mCreateAction(node)] : [createItem(kind, node)]
  }
  return [
    ...(node.kind === 'controller' ? [createItem('endpoint', node)] : []),
    ...(hasMigrations(node) ? [{ label: 'Применить миграции', op: 'migrate' as const, node }] : []),
    { label: 'Переименовать', op: 'rename', node },
    { label: 'Удалить', op: 'delete', node },
  ]
}

/** Создание в правой панели (FAQ 5, 13): плюс в заголовке раздела или контроллера. Null — у узла нет создания. */
export function panelCreate(node: TreeNode): CreateAction | null {
  const kind = node.kind === 'controller' ? 'endpoint' : SECTION_CREATE[node.kind]
  return kind ? createItem(kind, node) : null
}

/** «+ many-to-many» в разделе таблиц (FAQ 28, 57): открывает выбор двух таблиц связки. */
export function m2mCreateAction(node: TreeNode): CreateAction {
  return { label: 'Добавить таблицу m2m', op: 'create', kind: 'entity', anchor: node, m2m: true }
}

/** Пункты кнопки «+ Сервис» над деревом: по одному на шаблон, даже если шаблон один (FAQ 3). */
export function serviceMenuItems(templates: string[]): MenuItem[] {
  return templates.map((template) => ({ label: `${addLabel('service')}: ${template}`, op: 'createService', template }))
}

/** Выполняет мутацию, перечитывает дерево, при 409 восстанавливает выбор, выбирает `follow`. */
async function mutate(op: () => Promise<unknown>, followKey?: string): Promise<void> {
  let ok = true
  try {
    await op()
  } catch (error) {
    ok = false
    notifyError(error)
    if (!(error instanceof HttpError && error.status === 409)) return
  }
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
    return
  }
  if (ok && followKey) {
    const node = resolveSelection(treeStore.roots, { key: followKey, path: [] })
    if (node) treeStore.select(node)
  }
}

/** Создание без имени: бэкенд подбирает имя по умолчанию (FAQ 4). */
async function createCall(kind: CreateKind, anchor: TreeNode, id: string, template?: string, links: string[] = []): Promise<unknown> {
  switch (kind) {
    case 'service':
      return service.create({ id, name: '', template: template ?? '' })
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name: '' })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name: '', link_tables: links })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name: '', method: 'GET', path: '' })
  }
}

/** Создание: узел выбирается после перечитывания дерева. links — две таблицы связки m2m. */
async function create(kind: CreateKind, anchor: TreeNode | null, template?: string, links: string[] = []): Promise<void> {
  const id = crypto.randomUUID()
  const scope = anchor ?? { ...serviceRoot, children: [] }
  if (anchor) treeStore.expandWithAncestors(anchor)
  await mutate(() => createCall(kind, scope, id, template, links), `${kind}:${id}`)
}

/** Создание связки m2m сразу с двумя таблицами (FAQ 57): имена колонок и таблицы подбирает бэкенд. */
export async function createM2m(anchor: TreeNode, links: [string, string]): Promise<void> {
  return create('entity', anchor, undefined, links)
}

/**
 * «Создать» в диалоге m2m: раздел берётся до закрытия — закрытие обнуляет m2mDialog.anchor,
 * и без раздела запрос ушёл бы с пустым service_id (405).
 */
export async function confirmM2m(links: [string, string]): Promise<void> {
  const anchor = m2mDialog.anchor
  m2mDialog.anchor = null
  if (anchor) await createM2m(anchor, links)
}

/** Ошибка сохранения формы или дерева: тост; при 409 — перечитать дерево (FAQ 23). */
export function reportSaveError(error: unknown): void {
  notifyError(error)
  if (error instanceof HttpError && error.status === 409) {
    treeStore.reload().catch(notifyError)
  }
}

/** Сохранение из формы: запрос, затем перечитывание дерева. Ошибка уходит вызывающему. */
export async function saveForm(op: () => Promise<unknown>): Promise<void> {
  await op()
  await treeStore.reload()
}

function renameCall(node: TreeNode, name: string): Promise<unknown> {
  const { id } = node
  switch (node.kind) {
    case 'service':
      return service.update({ id, name })
    case 'entity':
      return entity.update({ id, name })
    case 'controller':
      return controller.update(controllerUpdate(node.data as TreeController, { name }))
    case 'endpoint':
      return endpoint.update(endpointUpdate(node.data as TreeEndpoint, { name }))
    default:
      return Promise.resolve()
  }
}

/** Переименование (inline, FAQ 6). */
export async function renameNode(node: TreeNode, name: string): Promise<void> {
  await mutate(() => renameCall(node, name), node.key)
}

function deleteCall(node: TreeNode): Promise<unknown> {
  const { id } = node
  switch (node.kind) {
    case 'service':
      return service.delete({ id })
    case 'entity':
      return entity.delete({ id })
    case 'controller':
      return controller.delete({ id })
    case 'endpoint':
      return endpoint.delete({ id })
    default:
      return Promise.resolve()
  }
}

/** Удаление после подтверждения (FAQ 7, 20). */
export async function deleteNode(node: TreeNode): Promise<void> {
  await mutate(() => deleteCall(node))
}

/** Выполняет пункт создания из меню. Переименование и удаление запускает дерево (диалоги). */
export async function runCreate(item: CreateItem): Promise<void> {
  if (item.op === 'createService') return create('service', null, item.template)
  if (item.m2m) {
    m2mDialog.anchor = item.anchor
    return
  }
  return create(item.kind, item.anchor)
}

/** Пустой узел для создания сервиса: сервисы стоят на верхнем уровне дерева. */
const serviceRoot: TreeNode = {
  key: 'root', kind: 'service', id: '', name: '', path: [], menu: 'service', draft: false, missing: [], parent: null, children: [], data: null,
}
