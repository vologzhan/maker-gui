import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { entity } from '../api/controller/entity'
import { service } from '../api/controller/service'
import { HttpError } from '../api/http'
import type { TreeController, TreeEndpoint, TreeEntity, TreeService } from '../api/response/tree'
import { controllerUpdate, endpointUpdate, entityUpdate } from './panel/requests'
import { addLabel, M2M_ADD_LABEL } from './labels'
import type { NodeCreateKind, CreateRequest, CreateValues } from './createDialog'
import { createDialog } from './createDialog.svelte'
import { treeStore } from './state.svelte'
import { resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

export type MenuItem =
  | { label: string; op: 'create'; request: CreateRequest }
  | { label: string; op: 'rename'; node: TreeNode }
  | { label: string; op: 'delete'; node: TreeNode }
  | { label: string; op: 'migrate'; node: TreeNode }

/** Разделы, в которых создаётся элемент: пункт меню раздела и плюс в его заголовке (FAQ 8, 13). */
const SECTION_CREATE: Partial<Record<NodeKind, NodeCreateKind>> = {
  controllers: 'controller',
  entities: 'entity',
}

/** Создание узла внутри якоря или сервиса: открывает окно создания. */
export type CreateAction = Extract<MenuItem, { op: 'create' }>

function createItem(kind: NodeCreateKind, anchor: TreeNode): CreateAction {
  const label = kind === 'm2m' ? M2M_ADD_LABEL : addLabel(kind)
  return { label, op: 'create', request: { kind, anchor } }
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

/** «+ many-to-many» в разделе таблиц (FAQ 28, 57): окно с именем и двумя таблицами связки. */
export function m2mCreateAction(node: TreeNode): CreateAction {
  return createItem('m2m', node)
}

/** «+ Сервис» (№20): окно с именем и шаблоном из шаблонов дерева; ничего не создаёт. */
export function openServiceDialog(): void {
  createDialog.request = { kind: 'service', templates: treeStore.templates }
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

function createCall(request: CreateRequest, values: CreateValues, id: string): Promise<unknown> {
  const { name, path, method } = values
  if (request.kind === 'service') return service.create({ id, name, template: values.template })
  const { anchor } = request
  switch (request.kind) {
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name, path })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name, link_tables: [] })
    case 'm2m':
      return entity.create({ service_id: anchor.id, id, name, link_tables: [...values.links] })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name, method, path })
  }
}

/**
 * «Создать» в окне (TASK 3, №7): запрос, перечитывание дерева, раскрытый якорь, выбор созданного узла,
 * окно закрывается. Ошибка создания уходит вызывающему — окно показывает её у себя, без тоста.
 */
export async function submitCreate(request: CreateRequest, values: CreateValues): Promise<void> {
  const id = crypto.randomUUID()
  await createCall(request, values, id)
  createDialog.request = null
  if (request.kind !== 'service') treeStore.expandWithAncestors(request.anchor)
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
    return
  }
  const kind: NodeKind = request.kind === 'm2m' ? 'entity' : request.kind
  const node = resolveSelection(treeStore.roots, { key: `${kind}:${id}`, path: [] })
  if (node) treeStore.select(node)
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
      return entity.update(entityUpdate(node.data as TreeEntity, { name }))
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

/** Выполняет пункт создания из меню: открывает окно создания. */
export async function runCreate(item: CreateAction): Promise<void> {
  createDialog.request = item.request
}
