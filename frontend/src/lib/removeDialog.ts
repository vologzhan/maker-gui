import { noun, TEXT, type ItemKind } from './dictionary'
import type { TreeService } from '../api/response/tree'
import type { TreeNode } from './tree'
import type { RemoveDialog } from './ui/RemoveConfirm.svelte'

function dialog(kind: ItemKind, name: string, text: string, requireName: string | null = null): RemoveDialog {
  return { title: TEXT.removeTitle(noun(kind), name), text, requireName }
}

function withCount(base: string, count: number): string {
  return count > 0 ? `${base} ${TEXT.removeCount(count)}` : base
}

export function removeDialog(node: TreeNode, count: number): RemoveDialog {
  const name = node.name
  switch (node.kind) {
    case 'service': {
      const realName = (node.data as TreeService).saved_name || name
      return dialog('service', realName, withCount(TEXT.removeService, count), realName || null)
    }
    case 'controller':
      return dialog('controller', name, withCount(TEXT.removeController, count))
    case 'entity':
      return dialog('entity', name, withCount(TEXT.removeEntity, count))
    case 'endpoint':
      return dialog('endpoint', name, withCount(TEXT.removeEndpoint, count))
    default:
      return {
        title: TEXT.removeItemTitle(name),
        text: count > 0 ? TEXT.removeCount(count) : TEXT.removeItem,
        requireName: null,
      }
  }
}

export function columnRemoveDialog(name: string): RemoveDialog {
  return dialog('column', name, TEXT.removeColumn)
}

export function fieldRemoveDialog(name: string): RemoveDialog {
  return dialog('field', name, TEXT.removeField)
}

export function dtoRemoveDialog(name: string, fieldCount: number): RemoveDialog {
  return dialog('dto', name, fieldCount > 0 ? TEXT.removeDtoFields(fieldCount) : TEXT.removeDto)
}
