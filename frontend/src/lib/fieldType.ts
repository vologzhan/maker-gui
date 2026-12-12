export function sourceOptions(isPath: boolean): string[] {
  return isPath ? ['path'] : ['query', 'body']
}

export function defaultSource(method: string): string {
  return method.toUpperCase() === 'GET' ? 'query' : 'body'
}

export type FieldPart = 'request' | 'response' | 'dto'

export function refName(name: string, id: string): string {
  return name === '' ? id : name
}

export function typeOptions(scalars: string[], dtoNames: string[]): string[] {
  return [...scalars, ...dtoNames]
}

export interface FieldLocks {
  name: boolean
  source: boolean
  hasSource: boolean
}

export function fieldLocks(part: FieldPart, source: string): FieldLocks {
  const isPath = part === 'request' && source === 'path'
  return { name: isPath, source: isPath, hasSource: part === 'request' }
}
