import type { FieldCreate } from '../../api/request/field'
import type { TreeClient, TreeEndpoint, TreeField, TreeService } from '../../api/response/tree'
import { refName, type SourceFlags } from '../fieldType'
import { savedName, savedNodeName } from '../savedName'
import { dtoUsages, isManualClient, type DtoSection, type TreeNode } from '../tree'
import type { SelectGroup } from '../ui/selectGroup'
import { httpMethod } from './requests'

export interface DtoOption {
  id: string
  name: string
}

export interface DtoGroup {
  key: string
  file: string
  dtos: DtoOption[]
}

export function createFieldBody(parentId: string, id: string, type: string, dtoId: string, sources: SourceFlags): FieldCreate {
  return { parent_id: parentId, id, dto_id: dtoId || undefined, name: '', type, array: false, optional: false, header: '', draft: true, ...sources }
}

export function dtoGroups(area: Pick<TreeService, 'requests' | 'responses'>, section: DtoSection, controller: string): DtoGroup[] {
  const files = section === 'request' ? area.requests : area.responses
  const groups = files.map((f) => ({
    key: f.id,
    file: refName(savedName(f), f.id),
    dtos: f.dtos.map((d) => ({ id: d.id, name: refName(savedName(d), d.id) })),
  }))
  const rank = (g: DtoGroup) => (g.file === controller ? 0 : 1)
  return groups.sort((a, b) => rank(a) - rank(b) || (a.file < b.file ? -1 : a.file > b.file ? 1 : 0))
}

export function dtoSelectGroups(node: TreeNode, section: DtoSection): SelectGroup[] {
  const area = apiArea(node)
  if (!area) return []
  const owner = ancestor(node, 'controller') ?? ancestor(node, 'dtoFile')
  return dtoGroups(area.data as TreeService | TreeClient, section, owner ? savedNodeName(owner) : '').map((g) => ({
    key: g.key,
    label: g.file,
    options: g.dtos.map((d) => ({ value: d.id, label: d.name })),
  }))
}

export function queryOnly(dto: TreeNode): boolean {
  const area = apiArea(dto)
  if (!area) return false
  const usages = dtoUsages(area, dto.id)
  return usages.length > 0 && usages.every((n) => n.kind === 'endpoint' && ['GET', 'DELETE'].includes(httpMethod((n.data as TreeEndpoint).method).toUpperCase()))
}

export function apiArea(node: TreeNode): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== 'service' && !isManualClient(n)) n = n.parent
  return n
}

export function ancestor(node: TreeNode, kind: TreeNode['kind']): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== kind) n = n.parent
  return n
}
