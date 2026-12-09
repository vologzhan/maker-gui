import { attribute } from '../api/controller/attribute'
import { controller } from '../api/controller/controller'
import { dto } from '../api/controller/dto'
import { endpoint } from '../api/controller/endpoint'
import { entity } from '../api/controller/entity'
import { field } from '../api/controller/field'
import { service } from '../api/controller/service'
import { HttpError } from '../api/http'
import type {
  TreeAttribute,
  TreeController,
  TreeEndpoint,
  TreeField,
  TreeService,
} from '../api/response/tree'
import { defaultName, endpointNames } from './names'
import { controllerUpdate, endpointUpdate } from './panel/requests'
import { treeStore } from './state.svelte'
import { isPathField } from './fieldType'
import { flatten, resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

/** Что создаётся: service — сервис; остальное — элемент внутри anchor. */
export type CreateKind = 'service' | 'controller' | 'entity' | 'endpoint' | 'dto' | 'attribute' | 'field'

export type MenuItem =
  | { label: string; op: 'createService'; template: string }
  | { label: string; op: 'create'; kind: CreateKind; anchor: TreeNode }
  | { label: string; op: 'rename'; node: TreeNode }
  | { label: string; op: 'delete'; node: TreeNode }

const CREATE_LABEL: Record<CreateKind, string> = {
  service: 'Создать сервис',
  controller: 'Создать контроллер',
  entity: 'Создать таблицу',
  endpoint: 'Создать endpoint',
  dto: 'Создать DTO-тип',
  attribute: 'Создать колонку',
  field: 'Создать поле',
}

const SECTION_CREATE: Partial<Record<NodeKind, { kind: CreateKind; label: string }>> = {
  controllers: { kind: 'controller', label: 'Создать контроллер' },
  entities: { kind: 'entity', label: 'Создать таблицу' },
  dtos: { kind: 'dto', label: 'Создать DTO-тип' },
  request: { kind: 'field', label: 'Создать поле запроса' },
  response: { kind: 'field', label: 'Создать поле ответа' },
}

export type CreateItem = Extract<MenuItem, { op: 'create' | 'createService' }>

function createItem(kind: CreateKind, anchor: TreeNode, label: string = CREATE_LABEL[kind]): MenuItem {
  return { label, op: 'create', kind, anchor }
}

/** Пункты меню (FAQ 2, 18, 19): разделы и Request/Response — только «Создать», фиксированный сервис — пусто. */
export function menuItems(node: TreeNode | null, templates: string[]): MenuItem[] {
  if (node === null) {
    return templates.map((template) => ({ label: `Создать сервис: ${template}`, op: 'createService', template }))
  }
  if (node.menu === 'none') return []
  if (node.menu === 'section') {
    const create = SECTION_CREATE[node.kind]
    return create ? [createItem(create.kind, node, 'Создать')] : []
  }
  // path-поле переименовывается и удаляется только изменением пути endpoint (FAQ 36)
  if (isPathField(node)) return creationItems(node)
  return [...creationItems(node), { label: 'Переименовать', op: 'rename', node }, { label: 'Удалить', op: 'delete', node }]
}

/** Создание внутри узла: разделы — дочерние, элементы — свой контейнер; колонка и поле создаются рядом с собой. */
function creationItems(node: TreeNode): MenuItem[] {
  switch (node.kind) {
    case 'service':
    case 'endpoint':
      return sectionItems(node)
    case 'controller':
      return [createItem('endpoint', node), ...sectionItems(node)]
    case 'entity':
      return [createItem('attribute', node)]
    case 'dto':
      return [createItem('field', node)]
    case 'attribute':
      return node.parent ? [createItem('attribute', node.parent)] : []
    case 'field':
      return node.parent ? [createItem('field', node.parent)] : []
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

function serviceOf(node: TreeNode): TreeNode {
  let n = node
  while (n.kind !== 'service' && n.parent) n = n.parent
  return n
}

function serviceData(node: TreeNode): TreeService {
  return serviceOf(node).data as TreeService
}

/** Имена, среди которых подбирается имя по умолчанию (FAQ 5). */
function namesIn(kind: CreateKind, anchor: TreeNode): string[] {
  switch (kind) {
    case 'service':
      return treeStore.roots.map((r) => r.name)
    case 'controller':
    case 'entity':
      return flatten(serviceOf(anchor).children).filter((n) => n.kind === kind).map((n) => n.name)
    case 'endpoint':
      return endpointNames(serviceData(anchor), anchor.id)
    default:
      return flatten(anchor.children).filter((n) => n.kind === kind).map((n) => n.name)
  }
}

function baseName(kind: CreateKind): string {
  return { service: 'service', controller: 'controller', entity: 'table', endpoint: 'endpoint', dto: 'dto', attribute: 'column', field: 'field' }[kind]
}

/** Уже существующие имена в области создания — подбираем свободное (FAQ 5). */
export function defaultNameFor(kind: CreateKind, anchor: TreeNode): string {
  const sep = kind === 'service' ? '-' : '_'
  return defaultName(namesIn(kind, anchor), baseName(kind), sep)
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

async function createCall(kind: CreateKind, anchor: TreeNode, name: string, id: string, template?: string): Promise<unknown> {
  switch (kind) {
    case 'service':
      return service.create({ id, name, template: template ?? '' })
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name, method: '', path: '' })
    case 'dto':
      return dto.create({ controller_id: anchor.id, id, name })
    case 'attribute':
      return attribute.create({
        entity_id: anchor.id, id, name_db: name, type_db: '', default: '', fk_table: '', fk_type: '',
        nullable: false, primary_key: false,
      })
    case 'field': {
      const part = anchor.kind === 'request' || anchor.kind === 'response' ? anchor.kind : 'dto'
      return field.create({ parent_id: anchor.id, id, part, name, type: '', array: false, optional: false, source: '' })
    }
  }
}

/** Создание: имя по умолчанию, узел выбирается после перечитывания дерева. */
async function create(kind: CreateKind, anchor: TreeNode | null, template?: string): Promise<void> {
  const id = crypto.randomUUID()
  const scope = anchor ?? { ...serviceRoot, children: [] }
  const name = defaultNameFor(kind, scope)
  if (anchor) treeStore.expandWithAncestors(anchor)
  await mutate(() => createCall(kind, scope, name, id, template), `${kind}:${id}`)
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
    case 'dto':
      return dto.update({ id, name })
    case 'attribute': {
      const a = node.data as TreeAttribute
      return attribute.update({
        id, name_db: name, type_db: a.type_db, default: a.default, fk_table: a.fk_table,
        fk_type: a.fk_type, nullable: a.nullable, primary_key: a.primary_key,
      })
    }
    case 'field': {
      const f = node.data as TreeField
      return field.update({ id, name, type: f.type, array: f.array, optional: f.optional, source: f.source })
    }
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
    case 'attribute':
      return attribute.delete({ id })
    case 'controller':
      return controller.delete({ id })
    case 'endpoint':
      return endpoint.delete({ id })
    case 'dto':
      return dto.delete({ id })
    case 'field':
      return field.delete({ id })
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
