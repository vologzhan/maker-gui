import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { entity } from '../api/controller/entity'
import { service } from '../api/controller/service'
import { HttpError } from '../api/http'
import type { TreeController, TreeEndpoint, TreeEntity } from '../api/response/tree'
import { controllerUpdate, endpointUpdate, entityUpdate } from './panel/requests'
import { addProps } from './dictionary'
import type { NodeCreateKind, CreateRequest, CreateValues } from './createDialog'
import { createDialog } from './createDialog.svelte'
import { treeStore } from './state.svelte'
import { resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

type Text = { label: string; text: string }

export type MenuItem =
  | (Text & { op: 'create'; request: CreateRequest })
  | (Text & { op: 'run'; style: 'add' | 'plain'; page: TreeNode | null; disabled?: boolean; run: () => unknown })
  | (Text & { op: 'rename'; node: TreeNode })
  | (Text & { op: 'delete'; node: TreeNode })

export type CreateAction = Extract<MenuItem, { op: 'create' }>
export type RunAction = Extract<MenuItem, { op: 'run' }>

const SECTION_CREATE: Partial<Record<NodeKind, NodeCreateKind>> = {
  controllers: 'controller',
  entities: 'entity',
}

export function createItem(kind: NodeCreateKind, anchor: TreeNode): CreateAction {
  return { ...addProps(kind), op: 'create', request: { kind, anchor } }
}

export function runAction(action: CreateAction | RunAction): unknown {
  if (action.op === 'create') return runCreate(action)
  return action.run()
}

export function sectionCreates(node: TreeNode): CreateAction[] {
  const kind = SECTION_CREATE[node.kind]
  if (!kind) return []
  return node.kind === 'entities' ? [createItem(kind, node), createItem('m2m', node)] : [createItem(kind, node)]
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
