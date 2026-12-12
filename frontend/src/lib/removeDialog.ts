import { noun, plural, TEXT, type Entity, type ItemKind } from './dictionary'
import type { TreeController, TreeEndpoint, TreeEntity, TreeService } from '../api/response/tree'
import type { TreeNode } from './tree'
import type { RemovedPart } from './ui/RemovedSummary.svelte'

export type RemoveDialog = { title: string; text: string; parts?: RemovedPart[]; requireName?: string | null }

function part(kind: Entity, names: string[]): RemovedPart[] {
  return names.length > 0 ? [{ kind, names }] : []
}

function columnNames(entity: TreeEntity): string[] {
  return entity.attributes.filter((a) => !(a.pk_row && !a.primary_key)).map((a) => a.name_db)
}

function fieldNames(endpoint: TreeEndpoint): string[] {
  return [...endpoint.request, ...endpoint.response].map((f) => f.name)
}

export function removedParts(node: TreeNode): RemovedPart[] {
  switch (node.kind) {
    case 'service': {
      const service = node.data as TreeService
      return [
        ...part('controller', service.controllers.map((c) => c.name)),
        ...part('endpoint', service.controllers.flatMap((c) => c.endpoints.map((e) => e.name))),
        ...part('entity', service.entities.map((e) => e.name)),
      ]
    }
    case 'controller': {
      const controller = node.data as TreeController
      return [
        ...part('endpoint', controller.endpoints.map((e) => e.name)),
        ...part('dto', controller.dtos.map((d) => d.name)),
      ]
    }
    case 'endpoint':
      return part('field', fieldNames(node.data as TreeEndpoint))
    case 'entity':
      return part('column', columnNames(node.data as TreeEntity))
    default:
      return []
  }
}

function sentence(kind: Entity, parts: RemovedPart[]): string {
  const total = parts.reduce((sum, p) => sum + p.names.length, 0)
  if (total === 0) return TEXT.removeAlone(noun(kind))
  if (kind === 'entity') return TEXT.removeEntityWith(plural('column', total))
  if (kind === 'dto') return TEXT.removeDtoWith(plural('field', total))
  return TEXT.removeWith(parts.map((p) => plural(p.kind, p.names.length)).join(', '))
}

function dialog(kind: ItemKind, name: string, parts: RemovedPart[] = [], requireName: string | null = null): RemoveDialog {
  return { title: TEXT.removeTitle(noun(kind), name), text: sentence(kind, parts), parts, requireName }
}

export function removeDialog(node: TreeNode): RemoveDialog {
  const name = node.name
  const parts = removedParts(node)
  switch (node.kind) {
    case 'service': {
      const realName = (node.data as TreeService).saved_name || name
      return dialog('service', realName, parts, realName || null)
    }
    case 'controller':
    case 'entity':
    case 'endpoint':
      return dialog(node.kind, name, parts)
    default:
      return { title: TEXT.removeItemTitle(name), text: TEXT.removeItem, parts, requireName: null }
  }
}

export function columnRemoveDialog(name: string): RemoveDialog {
  return dialog('column', name)
}

export function fieldRemoveDialog(name: string): RemoveDialog {
  return dialog('field', name)
}

export function dtoRemoveDialog(name: string, fieldNames: string[]): RemoveDialog {
  return dialog('dto', name, part('field', fieldNames))
}
