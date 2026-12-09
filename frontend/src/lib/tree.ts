import type {
  TreeAttribute,
  TreeController,
  TreeDto,
  TreeEndpoint,
  TreeEntity,
  TreeField,
  TreeGet,
  TreeService,
} from '../api/response/tree'

/** Вид узла. Разделы и Request/Response — виртуальные (нет в данных, только группировка). */
export type NodeKind =
  | 'service'
  | 'entities'
  | 'entity'
  | 'attribute'
  | 'controllers'
  | 'controller'
  | 'endpoint'
  | 'request'
  | 'response'
  | 'dtos'
  | 'dto'
  | 'field'

/** Какое меню показывать: сервис, раздел (только «Создать»), элемент, нет меню (сервис maker). */
export type MenuKind = 'service' | 'section' | 'item' | 'none'

export type NodeData =
  | TreeService
  | TreeEntity
  | TreeAttribute
  | TreeController
  | TreeEndpoint
  | TreeDto
  | TreeField
  | null

export interface TreeNode {
  /** Ключ: тип + id. Для разделов и Request/Response — тип + id родителя. */
  key: string
  kind: NodeKind
  id: string
  /** Заголовок: имя элемента или название раздела. */
  name: string
  /** Путь из сегментов: имена элементов, для разделов — их тип. Используется в URL и для восстановления. */
  path: string[]
  menu: MenuKind
  draft: boolean
  missing: string[]
  parent: TreeNode | null
  children: TreeNode[]
  /** Исходные данные ответа дерева; null у виртуальных узлов. */
  data: NodeData
}

const VIRTUAL: ReadonlySet<NodeKind> = new Set<NodeKind>([
  'entities',
  'controllers',
  'dtos',
  'request',
  'response',
])

export function isVirtual(kind: NodeKind): boolean {
  return VIRTUAL.has(kind)
}

type Extra = { draft?: boolean; missing?: string[] }

function makeNode(
  kind: NodeKind,
  id: string,
  name: string,
  parent: TreeNode | null,
  menu: MenuKind,
  data: NodeData,
  extra: Extra = {},
): TreeNode {
  const segment = isVirtual(kind) ? kind : name
  const node: TreeNode = {
    key: `${kind}:${id}`,
    kind,
    id,
    name,
    path: parent ? [...parent.path, segment] : [segment],
    menu,
    draft: extra.draft ?? false,
    missing: extra.missing ?? [],
    parent,
    children: [],
    data,
  }
  parent?.children.push(node)
  return node
}

/** Строит дерево по ответу `GET /api/tree`: возвращает сервисы верхнего уровня. */
export function buildTree(data: TreeGet): TreeNode[] {
  return data.services.map(buildService)
}

function buildService(s: TreeService): TreeNode {
  const root = makeNode('service', s.id, s.name, null, s.fixed ? 'none' : 'service', s)
  if (s.has_controllers) {
    const section = makeNode('controllers', s.id, 'Контроллеры', root, 'section', null)
    for (const c of s.controllers) buildController(s, c, section)
  }
  if (s.has_entities) {
    const section = makeNode('entities', s.id, 'База данных', root, 'section', null)
    for (const e of s.entities) buildEntity(e, section)
  }
  return root
}

function buildEntity(e: TreeEntity, parent: TreeNode): void {
  const node = makeNode('entity', e.id, e.name, parent, 'item', e)
  for (const a of e.attributes) {
    makeNode('attribute', a.id, a.name_db, node, 'item', a, { draft: a.draft, missing: a.missing })
  }
}

function buildController(s: TreeService, c: TreeController, parent: TreeNode): void {
  const node = makeNode('controller', c.id, c.name, parent, 'item', c)
  for (const ep of c.endpoints) buildEndpoint(s, ep, node)
  if (s.has_fields) {
    const section = makeNode('dtos', c.id, 'Типы DTO', node, 'section', null)
    for (const d of c.dtos) {
      const dto = makeNode('dto', d.id, d.name, section, 'item', d)
      for (const f of d.fields) buildField(f, dto)
    }
  }
}

function buildEndpoint(s: TreeService, ep: TreeEndpoint, parent: TreeNode): void {
  const node = makeNode('endpoint', ep.id, ep.name, parent, 'item', ep, { draft: ep.draft, missing: ep.missing })
  // поле под черновиком endpoint бэкенд не создаёт: сначала нужен метод
  if (!s.has_fields || ep.draft) return
  const request = makeNode('request', ep.id, 'Request', node, 'section', null)
  for (const f of ep.request) buildField(f, request)
  const response = makeNode('response', ep.id, 'Response', node, 'section', null)
  for (const f of ep.response) buildField(f, response)
}

function buildField(f: TreeField, parent: TreeNode): void {
  makeNode('field', f.id, f.name, parent, 'item', f, { draft: f.draft, missing: f.missing })
}

/** Все узлы дерева в порядке обхода (сверху вниз). */
export function flatten(roots: TreeNode[]): TreeNode[] {
  const out: TreeNode[] = []
  const walk = (nodes: TreeNode[]) => {
    for (const n of nodes) {
      out.push(n)
      walk(n.children)
    }
  }
  walk(roots)
  return out
}

export function samePath(a: string[], b: string[]): boolean {
  return a.length === b.length && a.every((seg, i) => seg === b[i])
}

/**
 * Восстанавливает выбор после перезагрузки дерева: сначала по ключу (id не менялся),
 * иначе по пути из имён (FAQ 23).
 */
export function resolveSelection(roots: TreeNode[], prev: { key: string | null; path: string[] }): TreeNode | null {
  const all = flatten(roots)
  if (prev.key !== null) {
    const byKey = all.find((n) => n.key === prev.key)
    if (byKey) return byKey
  }
  return all.find((n) => samePath(n.path, prev.path)) ?? null
}

/** Сколько элементов удалится вместе с узлом (без виртуальных разделов) — для диалога (FAQ 7). */
export function countRemoved(node: TreeNode): number {
  return node.children.reduce((sum, c) => sum + (isVirtual(c.kind) ? 0 : 1) + countRemoved(c), 0)
}

/** Путь в хэш URL: сегменты закодированы и разделены `/`. */
export function hashFromPath(path: string[]): string {
  return path.length === 0 ? '' : '#' + path.map(encodeURIComponent).join('/')
}

export function pathFromHash(hash: string): string[] {
  const body = hash.startsWith('#') ? hash.slice(1) : hash
  if (body === '') return []
  try {
    return body.split('/').map(decodeURIComponent)
  } catch {
    return []
  }
}
