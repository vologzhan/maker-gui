import { removeLabel, type ItemKind } from './dictionary'
import type { TreeNode } from './tree'
import type { RemoveDialog } from './ui/RemoveConfirm.svelte'

function dialog(kind: ItemKind, name: string, text: string, requireName: string | null = null): RemoveDialog {
  return { title: `${removeLabel(kind)} «${name}»?`, text, requireName }
}

function withCount(base: string, count: number): string {
  return count > 0 ? `${base} Всего будет удалено элементов: ${count}.` : base
}

export function removeDialog(node: TreeNode, count: number): RemoveDialog {
  const name = node.name
  switch (node.kind) {
    case 'service':
      return dialog('service', name, withCount('Сервис будет удалён.', count), name)
    case 'controller':
      return dialog('controller', name, withCount('Контроллер и его endpoint будут удалены.', count))
    case 'entity':
      return dialog('entity', name, withCount('Таблица и её колонки будут удалены.', count))
    case 'endpoint':
      return dialog('endpoint', name, withCount('Endpoint будет удалён.', count))
    default:
      return {
        title: `Удалить «${name}»?`,
        text: count > 0 ? `Всего будет удалено элементов: ${count}.` : 'Элемент будет удалён.',
        requireName: null,
      }
  }
}

export function columnRemoveDialog(name: string): RemoveDialog {
  return dialog('column', name, 'Колонка будет удалена.')
}

export function fieldRemoveDialog(name: string): RemoveDialog {
  return dialog('field', name, 'Поле будет удалено.')
}

export function dtoRemoveDialog(name: string, fieldCount: number): RemoveDialog {
  return dialog('dto', name, fieldCount > 0 ? `Вместе с ним будет удалено полей: ${fieldCount}.` : 'Тип будет удалён.')
}
