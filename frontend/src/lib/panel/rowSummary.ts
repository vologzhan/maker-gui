import type { TreeClient, TreeController, TreeDto, TreeDtoFile, TreeEntity, TreeService } from '../../api/response/tree'
import { plural, TEXT, type Entity } from '../dictionary'
import type { TreeNode } from '../tree'

export interface RowSummary {
  mark: string
  details: string | null
  count: string
}

const COUNTED: [TreeNode['kind'], Entity][] = [
  ['controllers', 'controller'],
  ['entities', 'entity'],
  ['dtoSection', 'file'],
]

function serviceCount(node: TreeNode): string {
  const sections = node.children.flatMap((child) => (child.kind === 'api' ? child.children : [child]))
  return COUNTED.map(([kind, entity]) => {
    const count = sections.filter((s) => s.kind === kind).reduce((sum, s) => sum + s.children.length, 0)
    return count > 0 ? plural(entity, count) : ''
  })
    .filter((text) => text !== '')
    .join(', ')
}

export function rowSummary(node: TreeNode): RowSummary {
  if (node.kind === 'service') return { mark: (node.data as TreeService).template, details: null, count: serviceCount(node) }
  if (node.kind === 'controller') return { mark: '', details: (node.data as TreeController).path, count: plural('endpoint', node.children.length) }
  if (node.kind === 'entity') {
    const entity = node.data as TreeEntity
    return { mark: entity.m2m ? TEXT.m2mMark : '', details: null, count: plural('column', entity.attributes.length) }
  }
  if (node.kind === 'dtoFile') return { mark: '', details: null, count: plural('dto', (node.data as TreeDtoFile).dtos.length) }
  if (node.kind === 'dto') return { mark: '', details: null, count: plural('field', (node.data as TreeDto).fields.length) }
  if (node.kind === 'client') {
    const client = node.data as TreeClient
    return { mark: client.stale.length > 0 ? TEXT.clientStaleMark : '', details: null, count: '' }
  }
  return { mark: '', details: null, count: '' }
}
