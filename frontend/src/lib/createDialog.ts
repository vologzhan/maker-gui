import { addLabel } from './dictionary'
import { HTTP_METHODS } from './panel/requests'
import { CONTROLLER_PATH, ENDPOINT_PATH, followed, type FollowRule } from './follow'
import { savedNodeName } from './savedName'
import { refName, type SourceFlags } from './fieldType'
import type { SelectGroup } from './ui/selectGroup'
import { followTableName } from './tableName'
import type { DtoSection, TreeNode } from './tree'

export type NodeCreateKind = 'controller' | 'endpoint' | 'entity' | 'file' | 'dto'

export type CreateKind = NodeCreateKind | 'service' | 'field' | 'endpointDto'

export const NEW_FILE = '__new_file__'

export type CreateRequest =
  | { kind: 'service'; templates: string[] }
  | { kind: NodeCreateKind; anchor: TreeNode }
  | { kind: 'field'; anchor: TreeNode; sources: SourceFlags; groups: SelectGroup[] }
  | { kind: 'endpointDto'; anchor: TreeNode; section: DtoSection; files: { id: string; name: string }[]; controllerName: string }

export type CreateValues = {
  name: string
  path: string
  method: string
  m2m: boolean
  links: [string, string]
  template: string
  type: string
  dtoId: string
  file: string
  fileName: string
}

export function emptyValues(templates: string[] = []): CreateValues {
  return { name: '', path: '', method: HTTP_METHODS[0], m2m: false, links: ['', ''], template: templates[0] ?? '', type: '', dtoId: '', file: '', fileName: '' }
}

export function initialValues(request: CreateRequest, fieldTypes: string[]): CreateValues {
  const base = emptyValues(request.kind === 'service' ? request.templates : [])
  if (request.kind === 'field') return { ...base, type: fieldTypes[0] ?? '' }
  if (request.kind === 'endpointDto') {
    const same = request.files.find((f) => f.name === request.controllerName)
    return { ...base, file: same?.id ?? NEW_FILE, fileName: request.controllerName }
  }

  return base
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

export function createTitle(kind: CreateKind): string {
  return addLabel(kind === 'endpointDto' ? 'dto' : kind)
}

export function linkTableOptions(anchor: TreeNode): string[] {
  return anchor.children.filter((n) => n.kind === 'entity').map((n) => refName(savedNodeName(n), n.id))
}
