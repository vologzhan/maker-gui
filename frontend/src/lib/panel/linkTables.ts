import { savedNodeName } from '../savedName'
import type { TreeNode } from '../tree'

export function linkTables(section: TreeNode | null): string[] {
  const names = (section?.children ?? []).filter((n) => n.kind === 'entity').map(savedNodeName).filter((name) => name !== '')
  return [...new Set(names)]
}
