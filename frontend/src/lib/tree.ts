import type {
  TreeController,
  TreeEndpoint,
  TreeEntity,
  TreeGet,
  TreeService,
} from '../api/response/tree'

/** Вид узла. Разделы «Контроллеры» и «Таблицы» — виртуальные (нет в данных, только группировка). */
export type NodeKind =
  | 'service'
  | 'entities'
  | 'entity'
  | 'controllers'
  | 'controller'
  | 'endpoint'

/** Какое меню показывать: сервис, раздел (только «Создать»), элемент, нет меню (сервис maker). */
export type MenuKind = 'service' | 'section' | 'item' | 'none'

export type NodeData =
  | TreeService
  | TreeEntity
  | TreeController
  | TreeEndpoint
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

const VIRTUAL: ReadonlySet<NodeKind> = new Set<NodeKind>(['entities', 'controllers'])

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
    for (const c of s.controllers) buildController(c, section)
  }
  if (s.has_entities) {
    const section = makeNode('entities', s.id, 'Таблицы', root, 'section', null)
    for (const e of s.entities) buildEntity(e, section)
  }
  return root
}

// колонки таблицы — в панели таблицы, в дерево не попадают (FAQ 10)
function buildEntity(e: TreeEntity, parent: TreeNode): void {
  makeNode('entity', e.id, e.name, parent, 'item', e)
}

// поля endpoint и DTO-типы настраиваются в панели, в дереве их нет (FAQ 2, 4)
function buildController(c: TreeController, parent: TreeNode): void {
  const node = makeNode('controller', c.id, c.name, parent, 'item', c)
  for (const ep of c.endpoints) buildEndpoint(ep, node)
}

function buildEndpoint(ep: TreeEndpoint, parent: TreeNode): void {
  makeNode('endpoint', ep.id, ep.name, parent, 'item', ep, { draft: ep.draft, missing: ep.missing })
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

/** Название раздела как в заголовке его страницы и в ссылке на странице сервиса (FAQ 9). */
export function sectionTitle(node: TreeNode): string {
  return node.kind === 'controllers' ? 'Группы контроллеров' : node.name
}

/** Сколько элементов удалится вместе с узлом (без виртуальных разделов) — для диалога (FAQ 7). */
export function countRemoved(node: TreeNode): number {
  return node.children.reduce((sum, c) => sum + (isVirtual(c.kind) ? 0 : 1) + countRemoved(c), 0)
}

/**
 * Путь из хэша или сохранённый путь может вести в бывший узел поля или DTO-типа (FAQ 12):
 * `[сервис, controllers, контроллер, dtos, …]` — к контроллеру, `[сервис, controllers, контроллер, endpoint, request|response, …]` — к endpoint.
 * Разбор по позиции сегмента: endpoint может называться `request`.
 */
export function resolveLegacyPath(path: string[]): string[] {
  if (path[1] === 'entities') return path.length >= 4 ? path.slice(0, 3) : path
  if (path[1] !== 'controllers') return path
  if (path.length >= 5 && path[3] === 'dtos') return path.slice(0, 3)
  if (path.length >= 5 && (path[4] === 'request' || path[4] === 'response')) return path.slice(0, 4)
  return path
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
