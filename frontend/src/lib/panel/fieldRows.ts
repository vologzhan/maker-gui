import type { FieldCreate } from '../../api/request/field'
import type { TreeController, TreeField, TreeService } from '../../api/response/tree'
import { defaultSource, fieldLocks, refName, type FieldLocks, type FieldPart } from '../fieldType'
import { savedName } from '../savedName'
import type { TreeNode } from '../tree'

export type TablePart = FieldPart

export interface FieldRow {
  field: TreeField
  locks: FieldLocks
  removable: boolean
}

export function fieldRows(fields: TreeField[], part: TablePart): FieldRow[] {
  return fields.map((field) => {
    const locks = fieldLocks(part, field.source)
    return { field, locks, removable: !locks.name }
  })
}

export function createFieldBody(parentId: string, part: TablePart, id: string, type: string, method: string): FieldCreate {
  const source = part === 'request' ? defaultSource(method) : ''
  return { parent_id: parentId, id, part, name: '', type, array: false, optional: false, source, draft: true }
}

export function dtoNamesOfController(controller: TreeController): string[] {
  return controller.dtos.map((d) => refName(savedName(d), d.id))
}

export function endpointDtoNames(node: TreeNode): string[] {
  const controller = ancestor(node, 'controller')
  return controller ? dtoNamesOfController(controller.data as TreeController) : []
}

export function hasFieldsOf(node: TreeNode): boolean {
  const service = ancestor(node, 'service')
  return service ? (service.data as TreeService).has_fields : false
}

export function ancestor(node: TreeNode, kind: TreeNode['kind']): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== kind) n = n.parent
  return n
}
