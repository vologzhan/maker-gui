/**
 * Варианты источника поля запроса (FAQ 33). Пусто — черновик. path-поля появляются
 * и исчезают вместе с параметрами пути endpoint (FAQ 36): обычному полю path не выбрать,
 * у path-поля источник не меняется.
 */
export function sourceOptions(isPath: boolean): string[] {
  return isPath ? ['path'] : ['', 'query', 'body']
}

/** Часть поля: request/response — поля endpoint, dto — поля DTO-типа (FAQ 34). */
export type FieldPart = 'request' | 'response' | 'dto'

/** Варианты типа: пусто (черновик), скаляры из бэкенда (TreeGet.field_types, FAQ 8), DTO-типы контроллера. */
export function typeOptions(scalars: string[], dtoNames: string[]): string[] {
  return ['', ...scalars, ...dtoNames]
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
