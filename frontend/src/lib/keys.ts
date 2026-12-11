import type { TreeNode } from './tree'

export type NavKey = 'ArrowUp' | 'ArrowDown' | 'ArrowLeft' | 'ArrowRight'

export type NavAction =
  | { type: 'select'; node: TreeNode }
  | { type: 'expand'; node: TreeNode }
  | { type: 'collapse'; node: TreeNode }

export function visibleNodes(roots: TreeNode[], isExpanded: (n: TreeNode) => boolean): TreeNode[] {
  const out: TreeNode[] = []
  const walk = (nodes: TreeNode[]) => {
    for (const n of nodes) {
      out.push(n)
      if (n.children.length > 0 && isExpanded(n)) walk(n.children)
    }
  }
  walk(roots)
  return out
}

export function navigate(
  roots: TreeNode[],
  selected: TreeNode | null,
  key: NavKey,
  isExpanded: (n: TreeNode) => boolean,
): NavAction | null {
  const visible = visibleNodes(roots, isExpanded)
  if (selected === null) {
    return visible.length > 0 ? { type: 'select', node: visible[0] } : null
  }
  const index = visible.findIndex((n) => n.key === selected.key)

  switch (key) {
    case 'ArrowDown': {
      if (index < 0) return null
      return { type: 'select', node: visible[Math.min(index + 1, visible.length - 1)] }
    }
    case 'ArrowUp': {
      if (index < 0) return null
      return { type: 'select', node: visible[Math.max(index - 1, 0)] }
    }
    case 'ArrowRight': {
      if (selected.children.length === 0) return null
      if (!isExpanded(selected)) return { type: 'expand', node: selected }
      return { type: 'select', node: selected.children[0] }
    }
    case 'ArrowLeft': {
      if (selected.children.length > 0 && isExpanded(selected)) return { type: 'collapse', node: selected }
      return selected.parent ? { type: 'select', node: selected.parent } : null
    }
  }
}
