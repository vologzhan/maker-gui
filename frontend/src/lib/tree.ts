import { ENTITY } from './dictionary'
import { savedName, savedNodeName } from './savedName'
import type { FieldError } from '../api/response'
import type {
  TreeClient,
  TreeController,
  TreeDto,
  TreeDtoFile,
  TreeEndpoint,
  TreeEntity,
  TreeGet,
  TreeService,
} from '../api/response/tree'

export type DtoSection = 'request' | 'response'

export type NodeKind =
  | 'services'
  | 'service'
  | 'api'
  | 'entities'
  | 'entity'
  | 'controllers'
  | 'controller'
  | 'endpoint'
  | 'clients'
  | 'client'
  | 'dtoSection'
  | 'dtoFile'
  | 'dto'

export type MenuKind = 'service' | 'section' | 'item' | 'none'

export type NodeData =
  | TreeService
  | TreeEntity
  | TreeController
  | TreeEndpoint
  | TreeDtoFile
  | TreeDto
  | TreeClient
  | null

export interface TreeNode {
  key: string
  kind: NodeKind
  id: string
  name: string
  path: string[]
  menu: MenuKind
  draft: boolean
  errors: FieldError[]
  section: DtoSection | null
  parent: TreeNode | null
  children: TreeNode[]
  data: NodeData
}

const VIRTUAL: ReadonlySet<NodeKind> = new Set<NodeKind>(['services', 'api', 'entities', 'controllers', 'clients', 'dtoSection'])

const SECTION_SEGMENT: Record<DtoSection, string> = { request: 'requests', response: 'responses' }
const DTO_SECTIONS: DtoSection[] = ['request', 'response']

export function isManualClient(node: TreeNode): boolean {
  return node.kind === 'client' && (node.data as TreeClient).source === ''
}

export function isClientSection(node: TreeNode): boolean {
  return node.kind === 'dtoSection' && node.parent?.kind === 'client'
}

export function isVirtual(kind: NodeKind): boolean {
  return VIRTUAL.has(kind)
}

type Extra = { draft: boolean; errors: FieldError[]; section?: DtoSection }

const NO_EXTRA: Extra = { draft: false, errors: [] }

export function nodeKey(kind: NodeKind, id: string, section: DtoSection | null = null): string {
  return kind === 'dtoSection' && section ? `${kind}:${section}:${id}` : `${kind}:${id}`
}

export function hasError(errors: FieldError[], name: string): boolean {
  return errors.some((e) => e.name === name)
}

export function errorMessage(errors: FieldError[], name: string): string {
  return errors.find((e) => e.name === name)?.message ?? ''
}

function segmentOf(kind: NodeKind, id: string, name: string, parent: TreeNode | null, section: DtoSection | null): string {
  if (kind === 'dtoSection' && section) return SECTION_SEGMENT[section]
  if (isVirtual(kind)) return kind
  const taken = parent?.children.some((c) => !isVirtual(c.kind) && c.path.at(-1) === name) ?? false
  return name === '' || taken ? id : name
}

function makeNode(
  kind: NodeKind,
  id: string,
  name: string,
  parent: TreeNode | null,
  menu: MenuKind,
  data: NodeData,
  extra: Extra = NO_EXTRA,
): TreeNode {
  const section = extra.section ?? parent?.section ?? null
  const segment = segmentOf(kind, id, data ? savedName(data) : name, parent, section)
  const path = kind === 'services' ? [] : parent ? [...parent.path, segment] : [segment]
  const node: TreeNode = {
    key: nodeKey(kind, id, kind === 'dtoSection' ? section : null),
    kind,
    id,
    name,
    path,
    menu,
    draft: extra.draft,
    errors: extra.errors,
    section,
    parent,
    children: [],
    data,
  }
  parent?.children.push(node)
  return node
}

export function servicesRoot(): TreeNode {
  return makeNode('services', 'root', ENTITY.service.many, null, 'section', null)
}

export function buildTree(data: TreeGet): TreeNode[] {
  const root = servicesRoot()
  for (const s of data.services) buildService(s, root)
  return [root]
}

function buildService(s: TreeService, parent: TreeNode): void {
  const root = makeNode('service', s.id, s.name, parent, s.fixed ? 'none' : 'service', s, s)
  if (s.has_api) buildApi(s, root)
  if (s.has_entities) {
    const section = makeNode('entities', s.id, ENTITY.entity.many, root, 'section', null)
    for (const e of s.entities) buildEntity(e, section)
  }
  if (s.has_clients) {
    const section = makeNode('clients', s.id, ENTITY.client.many, root, 'section', null)
    for (const c of s.clients) buildClient(c, section)
  }
}

function buildClient(c: TreeClient, parent: TreeNode): void {
  const node = makeNode('client', c.id, c.name, parent, 'item', c, c)
  if (c.source !== '') return
  for (const ep of c.endpoints) makeNode('endpoint', ep.id, ep.name, node, 'item', ep, ep)
  for (const section of DTO_SECTIONS) {
    const file = (section === 'request' ? c.requests : c.responses)[0]
    if (!file) continue
    const files = makeNode('dtoSection', file.id, ENTITY[section].many, node, 'section', file, { ...NO_EXTRA, section })
    for (const d of file.dtos) makeNode('dto', d.id, d.name, files, 'item', d, d)
  }
}

function buildApi(s: TreeService, parent: TreeNode): void {
  const api = makeNode('api', s.id, ENTITY.api.many, parent, 'section', null)
  const controllers = makeNode('controllers', s.id, ENTITY.controller.many, api, 'section', null)
  for (const c of s.controllers) buildController(c, controllers)
  for (const section of DTO_SECTIONS) {
    const files = section === 'request' ? s.requests : s.responses
    const node = makeNode('dtoSection', s.id, ENTITY[section].many, api, 'section', null, { ...NO_EXTRA, section })
    for (const f of files) buildDtoFile(f, node)
  }
}

function buildDtoFile(f: TreeDtoFile, parent: TreeNode): void {
  const node = makeNode('dtoFile', f.id, f.name, parent, 'item', f, f)
  for (const d of f.dtos) makeNode('dto', d.id, d.name, node, 'item', d, d)
}

function buildEntity(e: TreeEntity, parent: TreeNode): void {
  makeNode('entity', e.id, e.name, parent, 'item', e, e)
}

function buildController(c: TreeController, parent: TreeNode): void {
  const node = makeNode('controller', c.id, c.name, parent, 'item', c, c)
  for (const ep of c.endpoints) makeNode('endpoint', ep.id, ep.name, node, 'item', ep, ep)
}

export function flatten(roots: TreeNode[]): TreeNode[] {
  const out: TreeNode[] = []
  const walk = (nodes: TreeNode[]) => {
    for (const n of nodes) {
      out.push(n)
      walk(n.children)
    }
  }
  walk(roots)
  return out
}

function recordIds(node: TreeNode): string[] {
  switch (node.kind) {
    case 'entity':
      return (node.data as TreeEntity).attributes.map((a) => a.id)
    case 'dto':
      return (node.data as TreeDto).fields.map((f) => f.id)
    default:
      return []
  }
}

export function hasRecord(roots: TreeNode[], id: string): boolean {
  return flatten(roots).some((n) => n.id === id || recordIds(n).includes(id))
}

function usesDto(node: TreeNode, dtoId: string): boolean {
  if (node.kind === 'endpoint') {
    const e = node.data as TreeEndpoint
    return e.request_id === dtoId || e.response_id === dtoId
  }
  if (node.kind === 'dto') return (node.data as TreeDto).fields.some((f) => f.dto_id === dtoId)
  return false
}

export function dtoUsages(service: TreeNode, dtoId: string): TreeNode[] {
  return flatten(service.children).filter((n) => usesDto(n, dtoId))
}

export interface Usage {
  node: TreeNode
  label: string
  draft: boolean
}

function ownerService(node: TreeNode): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== 'service') n = n.parent
  return n
}

function ownerName(node: TreeNode): string {
  const service = ownerService(node)
  return service ? savedNodeName(service) : ''
}

export function endpointUsages(roots: TreeNode[], endpointId: string): Usage[] {
  return flatten(roots)
    .filter((n) => n.kind === 'client' && (n.data as TreeClient).endpoints.some((e) => e.source_id === endpointId))
    .map((n) => ({ node: n, label: `${ownerName(n)} / ${n.name}`, draft: false }))
}

export function tableUsages(roots: TreeNode[], table: TreeNode): Usage[] {
  const service = ownerName(table)
  const name = savedNodeName(table)
  return flatten(roots).flatMap((n) => {
    if (n.kind !== 'entity') return []
    return (n.data as TreeEntity).attributes
      .filter((a) => a.type === 'ek' && a.ek_service === service && a.ek_table === name)
      .map((a) => ({ node: n, label: `${ownerName(n)} / ${savedNodeName(n)} / ${savedName(a)}`, draft: a.draft }))
  })
}

export function usageLabel(node: TreeNode): string {
  return node.kind === 'endpoint' && node.parent ? `${node.parent.name} / ${node.name}` : node.name
}

export function samePath(a: string[], b: string[]): boolean {
  return a.length === b.length && a.every((seg, i) => seg === b[i])
}

export function resolveSelection(roots: TreeNode[], prev: { key: string | null; path: string[] }): TreeNode | null {
  const all = flatten(roots)
  if (prev.key !== null) {
    const byKey = all.find((n) => n.key === prev.key)
    if (byKey) return byKey
  }
  for (let length = prev.path.length; length >= 0; length--) {
    const path = prev.path.slice(0, length)
    const found = all.find((n) => samePath(n.path, path))
    if (found) return found
  }
  return null
}

export function resolveLegacyPath(path: string[]): string[] {
  if (path[1] === 'entities') return path.length >= 4 ? path.slice(0, 3) : path
  if (path[1] !== 'controllers') return path
  let keep = path.length
  if (path.length >= 5 && path[3] === 'dtos') keep = 3
  else if (path.length >= 5 && (path[4] === 'request' || path[4] === 'response')) keep = 4
  return [path[0], 'api', 'controllers', ...path.slice(2, keep)]
}

export function hashFromPath(path: string[]): string {
  return path.length === 0 ? '' : '#' + path.map(encodeURIComponent).join('/')
}

export function pathFromHash(hash: string): string[] {
  const body = hash.startsWith('#') ? hash.slice(1) : hash
  if (body === '') return []
  try {
    return body.split('/').map(decodeURIComponent)
  } catch {
    return []
  }
}
