import { SvelteMap } from 'svelte/reactivity'
import { ownIssue } from '../issues'
import type { TreeNode } from '../tree'

const rows = new SvelteMap<string, boolean>()

export function rowFailed(node: TreeNode): boolean {
  if (node.draft || ownIssue(node) === 'error') return true
  return node.kind === 'controller' && node.children.some((child) => ownIssue(child) === 'error')
}

export const openRows = {
  isOpen: (node: TreeNode): boolean => rows.get(node.key) ?? rowFailed(node),
  touched: (node: TreeNode): boolean => rows.has(node.key),
  set: (node: TreeNode, open: boolean): void => void rows.set(node.key, open),
}
