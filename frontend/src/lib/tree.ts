import { ENTITY } from './dictionary'
import { savedName } from './savedName'
import type {
  TreeController,
  TreeEndpoint,
  TreeEntity,
  TreeFieldError,
  TreeGet,
  TreeService,
} from '../api/response/tree'

export type NodeKind =
  | 'services'
  | 'service'
  | 'entities'
  | 'entity'
  | 'controllers'
  | 'controller'
  | 'endpoint'

export type MenuKind = 'service' | 'section' | 'item' | 'none'

export type NodeData =
  | TreeService
  | TreeEntity
  | TreeController
  | TreeEndpoint
  | null

export interface TreeNode {
  key: string
  kind: NodeKind
  id: string
  name: string
  path: string[]
  menu: MenuKind
  draft: boolean
  errors: TreeFieldError[]
  parent: TreeNode | null
  children: TreeNode[]
  data: NodeData
}

const VIRTUAL: ReadonlySet<NodeKind> = new Set<NodeKind>(['services', 'entities', 'controllers'])

export function isVirtual(kind: NodeKind): boolean {
  return VIRTUAL.has(kind)
}

type Extra = { draft: boolean; errors: TreeFieldError[] }

const NO_EXTRA: Extra = { draft: false, errors: [] }

export function hasError(errors: TreeFieldError[], name: string): boolean {
  return errors.some((e) => e.name === name)
}

export function errorMessage(errors: TreeFieldError[], name: string): string {
  return errors.find((e) => e.name === name)?.message ?? ''
}

function segmentOf(kind: NodeKind, id: string, name: string, parent: TreeNode | null): string {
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
  const segment = segmentOf(kind, id, data ? savedName(data) : name, parent)
  const path = kind === 'services' ? [] : parent ? [...parent.path, segment] : [segment]
  const node: TreeNode = {
    key: `${kind}:${id}`,
    kind,
    id,
    name,
    path,
    menu,
    draft: extra.draft,
    errors: extra.errors,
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
  if (s.has_controllers) {
    const section = makeNode('controllers', s.id, ENTITY.controller.many, root, 'section', null)
    for (const c of s.controllers) buildController(c, section)
  }
  if (s.has_entities) {
    const section = makeNode('entities', s.id, ENTITY.entity.many, root, 'section', null)
    for (const e of s.entities) buildEntity(e, section)
  }
}

function buildEntity(e: TreeEntity, parent: TreeNode): void {
  makeNode('entity', e.id, e.name, parent, 'item', e, e)
}

function buildController(c: TreeController, parent: TreeNode): void {
  const node = makeNode('controller', c.id, c.name, parent, 'item', c, c)
  for (const ep of c.endpoints) buildEndpoint(ep, node)
}

function buildEndpoint(ep: TreeEndpoint, parent: TreeNode): void {
  makeNode('endpoint', ep.id, ep.name, parent, 'item', ep, ep)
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
    case 'controller':
      return (node.data as TreeController).dtos.flatMap((d) => [d.id, ...d.fields.map((f) => f.id)])
    case 'endpoint': {
      const { request, response } = node.data as TreeEndpoint
      return [...request, ...response].map((f) => f.id)
    }
    default:
      return []
  }
}

export function hasRecord(roots: TreeNode[], id: string): boolean {
  return flatten(roots).some((n) => n.id === id || recordIds(n).includes(id))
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
  if (path.length >= 5 && path[3] === 'dtos') return path.slice(0, 3)
  if (path.length >= 5 && (path[4] === 'request' || path[4] === 'response')) return path.slice(0, 4)
  return path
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
