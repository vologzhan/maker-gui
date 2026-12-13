import type { TreeNode } from './tree'

export type Named = { saved_name: string } & ({ name: string } | { name_db: string })

export function savedName(item: Named): string {
  return item.saved_name || ('name_db' in item ? item.name_db : item.name)
}

export function savedNodeName(node: TreeNode): string {
  return node.data ? savedName(node.data) : node.name
}
