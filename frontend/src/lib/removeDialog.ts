import { removeLabel } from './labels'
import type { TreeNode } from './tree'

/** Тексты диалога удаления узла (решение 7, FAQ 8, 11). Подписи корзины — в labels.ts. */
export interface RemoveDialog {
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
        title: `${removeLabel('service')} «${name}»?`,
        text: withCount('Сервис будет удалён.', count),
        requireName: name,
      }
    case 'controller':
      return {
        title: `${removeLabel('controller')} «${name}»?`,
        text: withCount('Контроллер и его endpoint будут удалены.', count),
        requireName: null,
      }
    case 'entity':
      return {
        title: `${removeLabel('entity')} «${name}»?`,
        text: withCount('Таблица и её колонки будут удалены.', count),
        requireName: null,
      }
    case 'endpoint':
      return {
        title: `${removeLabel('endpoint')} «${name}»?`,
        text: withCount('Endpoint будет удалён.', count),
        requireName: null,
      }
    default:
      return {
        title: `Удалить «${name}»?`,
        text: count > 0 ? `Всего будет удалено элементов: ${count}.` : 'Элемент будет удалён.',
        requireName: null,
      }
  }
}
