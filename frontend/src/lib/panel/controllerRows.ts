import type { TreeController, TreeEndpoint } from '../../api/response/tree'
import type { TreeNode } from '../tree'
import { httpMethod } from './requests'

export interface EndpointRow {
  node: TreeNode
  name: string
  method: string
  path: string
}

export interface GroupRow {
  node: TreeNode
  name: string
  path: string
}

export function endpointRows(group: TreeNode): EndpointRow[] {
  return group.children
    .filter((c) => c.kind === 'endpoint')
    .map((c) => {
      const d = c.data as TreeEndpoint
      return { node: c, name: c.name, method: httpMethod(d.method), path: d.full_path }
    })
}

export function groupRows(section: TreeNode): GroupRow[] {
  return section.children
    .filter((c) => c.kind === 'controller')
    .map((c) => ({
      node: c,
      name: c.name,
      path: (c.data as TreeController).path,
    }))
}
