import type { GoTarget } from '../ui/GoToField.svelte'
import { treeStore } from '../state.svelte'
import type { TreeNode } from '../tree'

function nodeTarget(node: TreeNode, label: string): GoTarget {
  return {
    label,
    go: () => {
      treeStore.expandWithAncestors(node)
      treeStore.select(node)
    },
  }
}

export function tableTarget(section: TreeNode | null, name: string): GoTarget {
  if (name === '') return { reason: 'Таблица не выбрана' }
  const node = section?.children.find((child) => child.kind === 'entity' && child.name === name)
  return node ? nodeTarget(node, 'Перейти к таблице') : { reason: 'Таблица не найдена' }
}
