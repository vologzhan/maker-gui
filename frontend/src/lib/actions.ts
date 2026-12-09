import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { entity } from '../api/controller/entity'
import { service } from '../api/controller/service'
import { HttpError } from '../api/http'
import type { TreeController, TreeEndpoint, TreeService } from '../api/response/tree'
import { controllerUpdate, endpointUpdate } from './panel/requests'
import { treeStore } from './state.svelte'
import { resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

/** Что создаётся: service — сервис; остальное — элемент внутри anchor. */
export type CreateKind = 'service' | 'controller' | 'entity' | 'endpoint'

export type MenuItem =
  | { label: string; op: 'createService'; template: string }
  | { label: string; op: 'create'; kind: CreateKind; anchor: TreeNode }
  | { label: string; op: 'rename'; node: TreeNode }
  | { label: string; op: 'delete'; node: TreeNode }
  | { label: string; op: 'migrate'; node: TreeNode }

const CREATE_LABEL: Record<CreateKind, string> = {
  service: 'Создать сервис',
  controller: 'Создать группу контроллеров',
  entity: 'Создать таблицу',
  endpoint: 'Создать endpoint',
}

/** Разделы и их «Создать»: label — пункт внутри раздела; menuLabel — пункт меню самого раздела (FAQ 11, TASK 16). */
const SECTION_CREATE: Partial<Record<NodeKind, { kind: CreateKind; label: string; menuLabel: string }>> = {
  controllers: { kind: 'controller', label: CREATE_LABEL.controller, menuLabel: CREATE_LABEL.controller },
  entities: { kind: 'entity', label: CREATE_LABEL.entity, menuLabel: 'Создать' },
}

export type CreateItem = Extract<MenuItem, { op: 'create' | 'createService' }>
/** Создание узла внутри якоря (без createService). */
export type CreateAction = Extract<MenuItem, { op: 'create' }>

function createItem(kind: CreateKind, anchor: TreeNode, label: string = CREATE_LABEL[kind]): CreateAction {
  return { label, op: 'create', kind, anchor }
}

/** Сервис, в шаблоне которого есть миграции: только там есть `make migrate-up` (FAQ 27). */
function hasMigrations(node: TreeNode): boolean {
  return node.kind === 'service' && (node.data as TreeService | null)?.has_migrations === true
}

/** Пункты меню узла (FAQ 2, 9, 19): разделы — только «Создать», фиксированный сервис — пусто. Пустого места дерева нет (FAQ 3). */
export function menuItems(node: TreeNode): MenuItem[] {
  if (node.menu === 'none') return []
  if (node.menu === 'section') {
    const create = SECTION_CREATE[node.kind]
    return create ? [createItem(create.kind, node, create.menuLabel)] : []
  }
  return [
    ...creationItems(node),
    ...(hasMigrations(node) ? [{ label: 'Применить миграции', op: 'migrate' as const, node }] : []),
    { label: 'Переименовать', op: 'rename', node },
    { label: 'Удалить', op: 'delete', node },
  ]
}

/** Подписи кнопок-иконок правой панели: без «+ » (FAQ 13), плюс сам — иконка. */
const PANEL_CREATE_LABEL: Partial<Record<CreateKind, string>> = {
  controller: 'Группа контроллеров',
  entity: 'Таблица',
  endpoint: 'Endpoint',
}

/** Создание в правой панели (FAQ 5, 13): плюс в заголовке раздела или группы/контроллера. Null — у узла нет создания. */
export function panelCreate(node: TreeNode): CreateAction | null {
  const kind = node.kind === 'controller' ? 'endpoint' : SECTION_CREATE[node.kind]?.kind
  return kind ? createItem(kind, node, PANEL_CREATE_LABEL[kind]) : null
}

/** Пункты кнопки «+ Сервис» над деревом: по одному на шаблон, даже если шаблон один (FAQ 3). */
export function serviceMenuItems(templates: string[]): MenuItem[] {
  return templates.map((template) => ({ label: `Создать сервис: ${template}`, op: 'createService', template }))
}

/** Создание внутри узла: разделы — дочерние, элементы — свой контейнер; колонка создаётся рядом с собой. */
function creationItems(node: TreeNode): MenuItem[] {
  switch (node.kind) {
    case 'service':
      return sectionItems(node)
    case 'controller':
      return [createItem('endpoint', node)]
    default:
      return []
  }
}

function sectionItems(node: TreeNode): MenuItem[] {
  const items: MenuItem[] = []
  for (const child of node.children) {
    const create = SECTION_CREATE[child.kind]
    if (create) items.push(createItem(create.kind, child, create.label))
  }
  return items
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
async function createCall(kind: CreateKind, anchor: TreeNode, id: string, template?: string): Promise<unknown> {
  switch (kind) {
    case 'service':
      return service.create({ id, name: '', template: template ?? '' })
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name: '' })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name: '' })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name: '', method: 'GET', path: '' })
  }
}

/** Создание: узел выбирается после перечитывания дерева. */
async function create(kind: CreateKind, anchor: TreeNode | null, template?: string): Promise<void> {
  const id = crypto.randomUUID()
  const scope = anchor ?? { ...serviceRoot, children: [] }
  if (anchor) treeStore.expandWithAncestors(anchor)
  await mutate(() => createCall(kind, scope, id, template), `${kind}:${id}`)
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
  return create(item.kind, item.anchor)
}

/** Пустой узел для создания сервиса: сервисы стоят на верхнем уровне дерева. */
const serviceRoot: TreeNode = {
  key: 'root', kind: 'service', id: '', name: '', path: [], menu: 'service', draft: false, missing: [], parent: null, children: [], data: null,
}
