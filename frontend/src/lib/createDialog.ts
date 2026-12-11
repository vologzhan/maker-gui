import { addLabel } from './dictionary'
import { HTTP_METHODS } from './panel/requests'
import { CONTROLLER_PATH, ENDPOINT_PATH, followed, type FollowRule } from './follow'
import type { TreeNode } from './tree'

export type NodeCreateKind = 'controller' | 'endpoint' | 'entity' | 'm2m'

export type CreateKind = NodeCreateKind | 'service'

export type CreateRequest = { kind: 'service'; templates: string[] } | { kind: NodeCreateKind; anchor: TreeNode }

export type CreateValues = { name: string; path: string; method: string; links: [string, string]; template: string }

export type CreateField = 'name' | 'path' | 'method' | 'links' | 'template'

const REQUIRED: Record<CreateKind, CreateField[]> = {
  controller: ['name', 'path'],
  endpoint: ['name', 'method'],
  entity: ['name'],
  m2m: ['name', 'links'],
  service: ['name', 'template'],
}

export function emptyValues(templates: string[] = []): CreateValues {
  return { name: '', path: '', method: HTTP_METHODS[0], links: ['', ''], template: templates[0] ?? '' }
}

const FOLLOWS: Partial<Record<CreateKind, FollowRule>> = { controller: CONTROLLER_PATH, endpoint: ENDPOINT_PATH }

export function withName(kind: CreateKind, values: CreateValues, name: string): CreateValues {
  const rule = FOLLOWS[kind]
  return { ...values, name, path: rule ? followed(rule, values.name, values.path, name) : values.path }
}

function filled(field: CreateField, values: CreateValues): boolean {
  if (field === 'links') return values.links.every((link) => link !== '')
  return values[field].trim() !== ''
}

export function missingFields(kind: CreateKind, values: CreateValues): CreateField[] {
  return REQUIRED[kind].filter((field) => !filled(field, values))
}

export function isReady(kind: CreateKind, values: CreateValues): boolean {
  return missingFields(kind, values).length === 0
}

export function createTitle(kind: CreateKind): string {
  return kind === 'm2m' ? 'Связь many-to-many' : addLabel(kind)
}

export function linkTableOptions(anchor: TreeNode): string[] {
  return anchor.children.filter((n) => n.kind === 'entity' && !n.draft).map((n) => n.name)
}
