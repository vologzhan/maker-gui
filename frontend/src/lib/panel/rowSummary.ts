import type { TreeController, TreeEntity, TreeService } from '../../api/response/tree'
import { plural, TEXT } from '../dictionary'
import type { TreeNode } from '../tree'

export interface RowSummary {
  mark: string
  details: string | null
  count: string
}

function serviceCount(node: TreeNode): string {
  return node.children
    .map((section) => plural(section.kind === 'entities' ? 'entity' : 'controller', section.children.length))
    .join(', ')
}

export function rowSummary(node: TreeNode): RowSummary {
  if (node.kind === 'service') return { mark: (node.data as TreeService).template, details: null, count: serviceCount(node) }
  if (node.kind === 'controller') return { mark: '', details: (node.data as TreeController).path, count: plural('endpoint', node.children.length) }
  if (node.kind === 'entity') {
    const entity = node.data as TreeEntity
    return { mark: entity.m2m ? TEXT.m2mMark : '', details: null, count: plural('column', entity.attributes.length) }
  }
  return { mark: '', details: null, count: '' }
}
