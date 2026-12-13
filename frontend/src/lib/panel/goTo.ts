import { TEXT } from '../dictionary'
import type { GoTarget } from '../ui/GoToField.svelte'
import { treeStore } from '../state.svelte'
import { savedNodeName } from '../savedName'
import { flatten, type TreeNode } from '../tree'
import { ancestor } from './fieldRows'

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

export function dtoTarget(from: TreeNode, id: string | null): GoTarget {
  if (!id) return { reason: TEXT.dtoNotChosen }
  const service = ancestor(from, 'service')
  const node = service ? flatten(service.children).find((n) => n.kind === 'dto' && n.id === id) : undefined
  return node ? nodeTarget(node, TEXT.goToDto) : { reason: TEXT.dtoNotFound }
}
