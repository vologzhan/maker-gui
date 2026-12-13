import { noun, TEXT, type Entity, type ItemKind } from './dictionary'
import { savedName, savedNodeName, type Named } from './savedName'
import type { TreeController, TreeDto, TreeEndpoint, TreeService } from '../api/response/tree'
import type { TreeNode } from './tree'
import type { RemovedPart } from './ui/RemovedSummary.svelte'

export type RemoveDialog = { title: string; text: string; parts?: RemovedPart[]; requireName?: string | null }

function part(kind: Entity, items: Named[]): RemovedPart[] {
  return items.length > 0 ? [{ kind, names: items.map(savedName) }] : []
}

export function removedParts(node: TreeNode): RemovedPart[] {
  switch (node.kind) {
    case 'service': {
      const service = node.data as TreeService
      return [
        ...part('controller', service.controllers),
        ...part('endpoint', service.controllers.flatMap((c) => c.endpoints)),
        ...part('entity', service.entities),
      ]
    }
    case 'controller': {
      const controller = node.data as TreeController
      return [
        ...part('endpoint', controller.endpoints),
        ...part('dto', controller.dtos),
      ]
    }
    case 'endpoint': {
      const endpoint = node.data as TreeEndpoint
      return part('field', [...endpoint.request, ...endpoint.response])
    }
    default:
      return []
  }
}

function sentence(kind: Entity, parts: RemovedPart[]): string {
  return parts.length > 0 ? TEXT.removeWith : TEXT.removeAlone(noun(kind))
}

function dialog(kind: ItemKind, name: string, parts: RemovedPart[] = [], requireName: string | null = null): RemoveDialog {
  return { title: TEXT.removeTitle(noun(kind), name), text: sentence(kind, parts), parts, requireName }
}

export function removeDialog(node: TreeNode): RemoveDialog {
  const name = savedNodeName(node)
  const parts = removedParts(node)
  switch (node.kind) {
    case 'service':
      return dialog('service', name, parts, name || null)
    case 'entity':
      return { ...dialog('entity', name), text: '' }
    case 'controller':
    case 'endpoint':
      return dialog(node.kind, name, parts)
    default:
      return { title: TEXT.removeItemTitle(name), text: TEXT.removeItem, parts, requireName: null }
  }
}

export function columnRemoveDialog(column: Named): RemoveDialog {
  return dialog('column', savedName(column))
}

export function fieldRemoveDialog(field: Named): RemoveDialog {
  return dialog('field', savedName(field))
}

export function dtoRemoveDialog(dto: TreeDto): RemoveDialog {
  return dialog('dto', savedName(dto), part('field', dto.fields))
}
