import type { TreeNode } from '../tree'

export function linkTables(section: TreeNode | null): string[] {
  const names = (section?.children ?? []).filter((n) => n.kind === 'entity' && n.name !== '').map((n) => n.name)
  return [...new Set(names)]
}
