import { ENTITY } from '../dictionary'
import type { TreeNode } from '../tree'

export interface BackLink {
  node: TreeNode | null
  label: string
}

export function backLink(node: TreeNode): BackLink {
  const parent = node.parent
  return parent ? { node: parent, label: parent.name } : { node: null, label: ENTITY.service.many }
}
