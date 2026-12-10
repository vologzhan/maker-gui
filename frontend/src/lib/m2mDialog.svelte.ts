import type { TreeNode } from './tree'

/** Открытый диалог «+ many-to-many» (FAQ 57): раздел таблиц, в котором создаётся связка; null — закрыт. */
export const m2mDialog = $state<{ anchor: TreeNode | null }>({ anchor: null })

/** Таблицы раздела, из которых выбираются две для связки: записанные таблицы сервиса. */
export function linkTableOptions(anchor: TreeNode): string[] {
  return anchor.children.filter((n) => n.kind === 'entity' && !n.draft).map((n) => n.name)
}
