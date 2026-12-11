import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { entity } from '../api/controller/entity'
import { service } from '../api/controller/service'
import { HttpError } from '../api/http'
import type { TreeController, TreeEndpoint, TreeEntity, TreeService } from '../api/response/tree'
import { controllerUpdate, endpointUpdate, entityUpdate } from './panel/requests'
import { TEXT, addProps } from './dictionary'
import type { NodeCreateKind, CreateRequest, CreateValues } from './createDialog'
import { createDialog } from './createDialog.svelte'
import { treeStore } from './state.svelte'
import { resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

export type MenuItem =
  | { label: string; text: string; op: 'create'; request: CreateRequest }
  | { label: string; op: 'rename'; node: TreeNode }
  | { label: string; op: 'delete'; node: TreeNode }
  | { label: string; op: 'migrate'; node: TreeNode }

const SECTION_CREATE: Partial<Record<NodeKind, NodeCreateKind>> = {
  controllers: 'controller',
  entities: 'entity',
}

export type CreateAction = Extract<MenuItem, { op: 'create' }>

function createItem(kind: NodeCreateKind, anchor: TreeNode): CreateAction {
  return { ...addProps(kind), op: 'create', request: { kind, anchor } }
}

function hasMigrations(node: TreeNode): boolean {
  return node.kind === 'service' && (node.data as TreeService | null)?.has_migrations === true
}

export function menuItems(node: TreeNode): MenuItem[] {
  if (node.menu === 'none') return []
  if (node.kind === 'services') return [serviceCreateAction()]
  if (node.menu === 'section') {
    const kind = SECTION_CREATE[node.kind]
    if (!kind) return []
    return node.kind === 'entities' ? [createItem(kind, node), m2mCreateAction(node)] : [createItem(kind, node)]
  }
  return [
    ...(node.kind === 'controller' ? [createItem('endpoint', node)] : []),
    ...(hasMigrations(node) ? [{ label: TEXT.applyMigrations, op: 'migrate' as const, node }] : []),
    { label: TEXT.rename, op: 'rename', node },
    { label: TEXT.delete, op: 'delete', node },
  ]
}

export function panelCreate(node: TreeNode): CreateAction | null {
  const kind = node.kind === 'controller' ? 'endpoint' : SECTION_CREATE[node.kind]
  return kind ? createItem(kind, node) : null
}

export function m2mCreateAction(node: TreeNode): CreateAction {
  return createItem('m2m', node)
}

export function serviceCreateAction(): CreateAction {
  return { ...addProps('service'), op: 'create', request: { kind: 'service', templates: treeStore.templates } }
}

async function mutate(op: () => Promise<unknown>, followKey?: string): Promise<void> {
  let ok = true
  try {
    await op()
  } catch (error) {
    ok = false
    notifyError(error)
    if (!(error instanceof HttpError && error.status === 409)) return
  }
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
    return
  }
  if (ok && followKey) {
    const node = resolveSelection(treeStore.roots, { key: followKey, path: [] })
    if (node) treeStore.select(node)
  }
}

function createCall(request: CreateRequest, values: CreateValues, id: string): Promise<unknown> {
  const { name, path, method } = values
  if (request.kind === 'service') return service.create({ id, name, template: values.template })
  const { anchor } = request
  switch (request.kind) {
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name, path })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name, link_tables: [] })
    case 'm2m':
      return entity.create({ service_id: anchor.id, id, name, link_tables: [...values.links] })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name, method, path })
  }
}

export async function submitCreate(request: CreateRequest, values: CreateValues): Promise<void> {
  const id = crypto.randomUUID()
  await createCall(request, values, id)
  createDialog.request = null
  if (request.kind !== 'service') treeStore.expandWithAncestors(request.anchor)
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
    return
  }
  const kind: NodeKind = request.kind === 'm2m' ? 'entity' : request.kind
  const node = resolveSelection(treeStore.roots, { key: `${kind}:${id}`, path: [] })
  if (node) treeStore.select(node)
}

export function reportSaveError(error: unknown): void {
  notifyError(error)
  if (error instanceof HttpError && error.status === 409) {
    treeStore.reload().catch(notifyError)
  }
}

export async function saveForm(op: () => Promise<unknown>): Promise<void> {
  await op()
  await treeStore.reload()
}

export async function saveOrReport(op: () => Promise<unknown>): Promise<void> {
  try {
    await saveForm(op)
  } catch (error) {
    reportSaveError(error)
  }
}

function renameCall(node: TreeNode, name: string): Promise<unknown> {
  const { id } = node
  switch (node.kind) {
    case 'service':
      return service.update({ id, name })
    case 'entity':
      return entity.update(entityUpdate(node.data as TreeEntity, { name }))
    case 'controller':
      return controller.update(controllerUpdate(node.data as TreeController, { name }))
    case 'endpoint':
      return endpoint.update(endpointUpdate(node.data as TreeEndpoint, { name }))
    default:
      return Promise.resolve()
  }
}

export async function renameNode(node: TreeNode, name: string): Promise<void> {
  await mutate(() => renameCall(node, name), node.key)
}

function deleteCall(node: TreeNode): Promise<unknown> {
  const { id } = node
  switch (node.kind) {
    case 'service':
      return service.delete({ id })
    case 'entity':
      return entity.delete({ id })
    case 'controller':
      return controller.delete({ id })
    case 'endpoint':
      return endpoint.delete({ id })
    default:
      return Promise.resolve()
  }
}

export async function deleteNode(node: TreeNode): Promise<void> {
  await mutate(() => deleteCall(node))
}

export async function runCreate(item: CreateAction): Promise<void> {
  createDialog.request = item.request
}
