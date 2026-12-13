import type { DtoSection } from './tree'

export type SourceFlags = { from_path: boolean; from_header: boolean; from_body: boolean; from_query: boolean }

export const NO_SOURCES: SourceFlags = { from_path: false, from_header: false, from_body: false, from_query: false }

export function hasSources(section: DtoSection | null): boolean {
  return section === 'request'
}

export function defaultSources(section: DtoSection | null, query: boolean): SourceFlags {
  if (!hasSources(section)) return NO_SOURCES
  return { ...NO_SOURCES, from_query: query, from_body: !query }
}

export function refName(name: string, id: string): string {
  return name === '' ? id : name
}

export const OBJECT_TYPE = 'object'

export function headerHint(name: string): string {
  return name
    .split('_')
    .filter((part) => part !== '')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join('-')
}
