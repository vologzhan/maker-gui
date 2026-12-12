import { addLabel } from './dictionary'
import { HTTP_METHODS } from './panel/requests'
import { CONTROLLER_PATH, ENDPOINT_PATH, followed, type FollowRule } from './follow'
import { followTableName } from './tableName'
import type { TreeNode } from './tree'

export type NodeCreateKind = 'controller' | 'endpoint' | 'entity'

export type CreateKind = NodeCreateKind | 'service'

export type CreateRequest = { kind: 'service'; templates: string[] } | { kind: NodeCreateKind; anchor: TreeNode }

export type CreateValues = { name: string; path: string; method: string; m2m: boolean; links: [string, string]; template: string }

export type CreateField = 'name' | 'path' | 'method' | 'links' | 'template'

const REQUIRED: Record<CreateKind, CreateField[]> = {
  controller: ['name', 'path'],
  endpoint: ['name', 'method'],
  entity: ['name'],
  service: ['name', 'template'],
}

export function emptyValues(templates: string[] = []): CreateValues {
  return { name: '', path: '', method: HTTP_METHODS[0], m2m: false, links: ['', ''], template: templates[0] ?? '' }
}

const FOLLOWS: Partial<Record<CreateKind, FollowRule>> = { controller: CONTROLLER_PATH, endpoint: ENDPOINT_PATH }

export function withName(kind: CreateKind, values: CreateValues, name: string): CreateValues {
  const rule = FOLLOWS[kind]
  return { ...values, name, path: rule ? followed(rule, values.name, values.path, name) : values.path }
}

export function withLink(values: CreateValues, index: 0 | 1, table: string): CreateValues {
  const links: [string, string] = [...values.links]
  links[index] = table
  return { ...values, links, name: followTableName(values.name, values.links, links) }
}

function required(kind: CreateKind, values: CreateValues): CreateField[] {
  return kind === 'entity' && values.m2m ? [...REQUIRED[kind], 'links'] : REQUIRED[kind]
}

function filled(field: CreateField, values: CreateValues): boolean {
  if (field === 'links') return values.links.every((link) => link !== '')
  return values[field].trim() !== ''
}

export function missingFields(kind: CreateKind, values: CreateValues): CreateField[] {
  return required(kind, values).filter((field) => !filled(field, values))
}

export function isReady(kind: CreateKind, values: CreateValues): boolean {
  return missingFields(kind, values).length === 0
}

export function createTitle(kind: CreateKind): string {
  return addLabel(kind)
}

export function linkTableOptions(anchor: TreeNode): string[] {
  return anchor.children.filter((n) => n.kind === 'entity' && !n.draft).map((n) => n.name)
}
