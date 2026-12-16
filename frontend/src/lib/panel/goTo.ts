import { TEXT } from '../dictionary'
import type { GoTarget } from '../ui/GoToField.svelte'
import { treeStore } from '../state.svelte'
import { savedNodeName } from '../savedName'
import { flatten, type TreeNode } from '../tree'
import { ancestor, apiArea } from './fieldRows'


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
  const area = apiArea(from)
  const node = area ? flatten(area.children).find((n) => n.kind === 'dto' && n.id === id) : undefined
  return node ? nodeTarget(node, TEXT.goToDto) : { reason: TEXT.dtoNotFound }
}

export function ekTableTarget(roots: TreeNode[], service: string, table: string): GoTarget {
  if (table === '') return { reason: TEXT.tableNotChosen }
  const node = flatten(roots).find((n) => {
    const owner = n.kind === 'entity' ? ancestor(n, 'service') : null
    return owner !== null && savedNodeName(owner) === service && savedNodeName(n) === table
  })
  return node ? nodeTarget(node, TEXT.goToTable) : { reason: TEXT.tableNotFound }
}
