import { ENTITY } from './dictionary'
import { isVirtual, type TreeNode } from './tree'

export const HOME_TITLE = ENTITY.service.many

export function pageTitle(node: TreeNode | null): string {
  if (!node) return HOME_TITLE
  const parts: string[] = []
  for (let n: TreeNode | null = node; n; n = n.parent) {
    if (!isVirtual(n.kind) || n === node || n === node.parent) parts.push(n.name)
  }
  return parts.join(' — ')
}
