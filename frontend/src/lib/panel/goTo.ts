import { TEXT } from '../dictionary'
import type { GoTarget } from '../ui/GoToField.svelte'
import { treeStore } from '../state.svelte'
import { savedNodeName } from '../savedName'
import type { TreeNode } from '../tree'

export function nodeTarget(node: TreeNode, label: string): GoTarget {
  return {
    label,
    go: () => treeStore.select(node),
  }
}

export function tableTarget(section: TreeNode | null, name: string): GoTarget {
  if (name === '') return { reason: TEXT.tableNotChosen }
  const node = section?.children.find((child) => child.kind === 'entity' && savedNodeName(child) === name)
  return node ? nodeTarget(node, TEXT.goToTable) : { reason: TEXT.tableNotFound }
}
