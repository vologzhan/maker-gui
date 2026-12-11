import type { TreeNode } from '../tree'

/** Цель кнопки «Перейти к таблице» (№15): узел таблицы или причина неактивности. */
export type TableTarget = { node: TreeNode } | { reason: string }

/** Таблица раздела по имени: пустое имя — «Таблица не выбрана», нет такой — «Таблица не найдена». */
export function tableTarget(section: TreeNode | null, name: string): TableTarget {
  if (name === '') return { reason: 'Таблица не выбрана' }
  const node = section?.children.find((child) => child.kind === 'entity' && child.name === name)
  return node ? { node } : { reason: 'Таблица не найдена' }
}
