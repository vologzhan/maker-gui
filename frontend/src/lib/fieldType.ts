import type { TreeNode } from './tree'

/** Скалярные типы полей DTO (FAQ 34). */
export const SCALAR_TYPES = ['string', 'int', 'int64', 'float64', 'bool', 'uuid', 'time'] as const

/**
 * Варианты источника поля запроса (FAQ 33). Пусто — черновик. path-поля появляются
 * и исчезают вместе с параметрами пути endpoint (FAQ 36): обычному полю path не выбрать,
 * у path-поля источник не меняется.
 */
export function sourceOptions(isPath: boolean): string[] {
  return isPath ? ['path'] : ['', 'query', 'body']
}

/** Поле запроса с источником path (синхронизируется с путём endpoint). */
export function isPathField(node: TreeNode): boolean {
  return node.kind === 'field' && partOf(node) === 'request' && (node.data as { source?: string } | null)?.source === 'path'
}

export type FieldPart = 'request' | 'response' | 'dto'

/** Варианты типа: пусто (черновик), скаляры, DTO-типы того же контроллера. */
export function typeOptions(dtoNames: string[]): string[] {
  return ['', ...SCALAR_TYPES, ...dtoNames]
}

/** Имена DTO-типов контроллера, которому принадлежит узел (FAQ 34: ссылки только внутри контроллера). */
export function dtoNamesOf(node: TreeNode): string[] {
  let n: TreeNode | null = node
  while (n && n.kind !== 'controller') n = n.parent
  if (!n) return []
  const section = n.children.find((c) => c.kind === 'dtos')
  return section ? section.children.map((c) => c.name) : []
}

/** Часть поля: request/response — раздел endpoint, dto — внутри DTO-типа. */
export function partOf(node: TreeNode): FieldPart {
  return node.parent?.kind === 'dto' ? 'dto' : node.parent?.kind === 'response' ? 'response' : 'request'
}

export interface FieldLocks {
  /** Имя заблокировано: у path-поля имя синхронизируется с путём endpoint (FAQ 36). */
  name: boolean
  /** Источник заблокирован у path-поля. */
  source: boolean
  /** Поле источника есть только у request-полей. */
  hasSource: boolean
}

export function fieldLocks(part: FieldPart, source: string): FieldLocks {
  const isPath = part === 'request' && source === 'path'
  return { name: isPath, source: isPath, hasSource: part === 'request' }
}
