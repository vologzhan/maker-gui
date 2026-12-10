import type { TreeNode } from '../tree'

/** Стрелка назад страницы (TASK 2, FAQ 6): родитель по дереву; node null — главная «Сервисы». */
export interface BackLink {
  node: TreeNode | null
  label: string
}

export function backLink(node: TreeNode): BackLink {
  const parent = node.parent
  return parent ? { node: parent, label: parent.name } : { node: null, label: 'Сервисы' }
}
