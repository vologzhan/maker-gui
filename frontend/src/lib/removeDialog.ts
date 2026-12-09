import type { TreeNode } from './tree'

/** Подписи и тексты удаления узла: шапка вкладки и дерево берут их отсюда (решение 7, FAQ 8, 11). */
export interface RemoveDialog {
  /** Подпись кнопки удаления на вкладке. */
  label: string
  title: string
  text: string
  /** Если задано — удаление только после ввода этого имени (сервис, FAQ 8). */
  requireName: string | null
}

function withCount(base: string, count: number): string {
  return count > 0 ? `${base} Всего будет удалено элементов: ${count}.` : base
}

/** count — сколько элементов удалится вместе с узлом (countRemoved). */
export function removeDialog(node: TreeNode, count: number): RemoveDialog {
  const name = node.name
  switch (node.kind) {
    case 'service':
      return {
        label: 'Удалить сервис',
        title: `Удалить сервис «${name}»?`,
        text: withCount('Сервис будет удалён.', count),
        requireName: name,
      }
    case 'controller':
      return {
        label: 'Удалить группу контроллеров',
        title: `Удалить группу контроллеров «${name}»?`,
        text: withCount('Группа контроллеров и её endpoint будут удалены.', count),
        requireName: null,
      }
    case 'entity':
      return {
        label: 'Удалить таблицу',
        title: `Удалить таблицу «${name}»?`,
        text: withCount('Таблица и её колонки будут удалены.', count),
        requireName: null,
      }
    case 'endpoint':
      return {
        label: 'Удалить endpoint',
        title: `Удалить endpoint «${name}»?`,
        text: withCount('Endpoint будет удалён.', count),
        requireName: null,
      }
    default:
      return {
        label: 'Удалить',
        title: `Удалить «${name}»?`,
        text: count > 0 ? `Всего будет удалено элементов: ${count}.` : 'Элемент будет удалён.',
        requireName: null,
      }
  }
}
