import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { dto } from '../api/controller/dto'
import { entity } from '../api/controller/entity'
import { field } from '../api/controller/field'
import { service } from '../api/controller/service'
import { HttpError, type FieldError } from '../api/http'
import type { TreeController, TreeEndpoint, TreeEntity, TreeService } from '../api/response/tree'
import { attributeUpdate, controllerUpdate, endpointUpdate, entityUpdate, serviceUpdate, type AttributeChange } from './panel/requests'
import type { M2mBody } from './panel/m2mRow'
import type { EntityUpdate } from '../api/request/entity'
import { attribute } from '../api/controller/attribute'
import type { TreeAttribute } from '../api/response/tree'
import { attributeDialog, linkTableDialog, renameTableDialog, type WriteDialog, type WriteInfo } from './writeDialog'
import { ancestor, createFieldBody } from './panel/fieldRows'
import { errorsOf } from './ui/fieldErrors'
import { addProps, TEXT } from './dictionary'
import { linkViews, type RawLink } from './linkedView'
import { markLinkedGone, openLinked, type LinkChoice, type LinkedList, type Submit } from './linkedChange.svelte'
import { Cancelled } from './autosave'
import type { Named } from './savedName'
import { removeDialog, type RemoveDialog } from './removeDialog'
import type { NodeCreateKind, CreateRequest, CreateValues } from './createDialog'
import { createDialog } from './createDialog.svelte'
import { treeStore } from './state.svelte'
import { hasRecord, resolveSelection, type NodeKind, type TreeNode } from './tree'
import { notifyError } from './toasts.svelte'

type Text = { label: string; text: string }

export type MenuItem =
  | (Text & { op: 'create'; request: CreateRequest })
  | (Text & { op: 'run'; style: 'add' | 'add-muted' | 'plain'; page: TreeNode | null; disabled?: boolean; run: () => unknown })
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
  return [createItem(kind, node)]
}

export function serviceCreateAction(): CreateAction {
  return { ...addProps('service'), op: 'create', request: { kind: 'service', templates: treeStore.templates } }
}

function bodyErrors(body: unknown): FieldError[] {
  const errors = (body as { errors?: unknown } | null)?.errors
  return Array.isArray(errors) ? (errors as FieldError[]) : []
}

async function mutate(op: () => Promise<unknown>, followKey?: string): Promise<void> {
  let threw = false
  let failed: FieldError[] = []
  try {
    failed = bodyErrors(await op())
    if (failed.length > 0) notifyError(new Error(failed[0].message))
  } catch (error) {
    if (error instanceof Cancelled) return
    threw = true
    failed = errorsOf(error)
    notifyError(error)
    if (!reloadsAfter(error)) return
  }
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
    return
  }
  if ((!threw || failed.length > 0) && followKey) {
    const node = resolveSelection(treeStore.roots, { key: followKey, path: [] })
    if (node) treeStore.select(node)
  }
}

function createCall(request: CreateRequest, values: CreateValues, id: string): Promise<unknown> {
  const { name, path, method } = values
  if (request.kind === 'service') return service.create({ id, name, template: values.template, draft: false })
  const { anchor } = request
  switch (request.kind) {
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name, path, draft: false })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name, link_tables: values.m2m ? [...values.links] : [], draft: false })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name, method, path, draft: false })
    case 'dto':
      return dto.create({ controller_id: anchor.id, id, name, draft: false })
    case 'field':
      return field.create({ ...createFieldBody(anchor.id, request.part, id, values.type, request.method), name, draft: false })
  }
}

function openKey(request: CreateRequest, id: string): string {
  switch (request.kind) {
    case 'service':
      return `service:${id}`
    case 'dto':
      return request.anchor.key
    case 'field':
      return request.part === 'dto' ? (ancestor(request.anchor, 'controller') ?? request.anchor).key : request.anchor.key
    default:
      return `${request.kind}:${id}`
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
  const node = resolveSelection(treeStore.roots, { key: openKey(request, id), path: [] })
  if (node) treeStore.select(node)
}

function reloadsAfter(error: unknown): boolean {
  return error instanceof HttpError && (error.errors.length > 0 || error.status === 409)
}

export function reportSaveError(error: unknown): void {
  notifyError(error)
  if (reloadsAfter(error)) {
    treeStore.reload().catch(notifyError)
  }
}

export async function saveForm(op: () => Promise<unknown>): Promise<void> {
  const failed = bodyErrors(await op())
  await treeStore.reload()
  const unnamed = failed.find((e) => e.name === '')
  if (unnamed) notifyError(new Error(unnamed.message))
}

export async function saveOrReport(op: () => Promise<unknown>): Promise<void> {
  try {
    await saveForm(op)
  } catch (error) {
    if (error instanceof Cancelled) return
    reportSaveError(error)
  }
}

type WriteResult = {
  errors?: FieldError[]
  linked: ({ version: string; links: RawLink[] } & WriteInfo) | null
}

export async function writeLinked<R extends WriteResult>(
  send: (version: string, choices: LinkChoice[]) => Promise<R>,
  dialog: (linked: NonNullable<R['linked']>) => WriteDialog,
  id: string,
): Promise<{ errors: FieldError[] }> {
  const first = await send('', [])
  if (first.linked === null) return { errors: first.errors ?? [] }
  const saved = await openLinked({
    ...dialog(first.linked),
    linked: toList(first.linked),
    submit: async (version, choices) => {
      let next: R
      try {
        next = await send(version, choices)
      } catch (error) {
        await reloadAfter(error, id)
        throw error
      }
      const errors = next.errors ?? []
      if (errors.length > 0) throw new Error(errors[0].message)
      return next.linked === null ? null : { ...toList(next.linked), texts: dialog(next.linked) }
    },
  })
  if (!saved) throw new Cancelled()
  return { errors: [] }
}

export function writeEntity(body: EntityUpdate, dialog: (first: WriteResult['linked'] & object) => WriteDialog): Promise<{ errors: FieldError[] }> {
  return writeLinked<Awaited<ReturnType<typeof entity.update>>>(
    (version, choices) => entity.update({ ...body, version, choices }),
    dialog,
    body.id,
  )
}

export function renameEntity(d: TreeEntity, name: string): Promise<{ errors: FieldError[] }> {
  return writeEntity(entityUpdate(d, { name }), () => renameTableDialog(d, name))
}

export function writeM2m(d: TreeEntity, body: M2mBody): Promise<{ errors: FieldError[] }> {
  return writeEntity({ ...body, version: '', choices: [] }, () => linkTableDialog(d, body.name))
}

export function writeAttribute(table: Named, a: TreeAttribute, change: AttributeChange): Promise<{ errors: FieldError[] }> {
  const body = attributeUpdate(a, change)
  return writeLinked(
    (version, choices) => attribute.update({ ...body, version, choices }),
    (linked) => attributeDialog(table, a, change, linked),
    a.id,
  )
}

function renameCall(node: TreeNode, name: string): Promise<unknown> {
  switch (node.kind) {
    case 'service':
      return service.update(serviceUpdate(node.data as TreeService, { name }))
    case 'entity':
      return renameEntity(node.data as TreeEntity, name)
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
    case 'controller':
      return controller.delete({ id })
    case 'endpoint':
      return endpoint.delete({ id })
    default:
      return Promise.resolve()
  }
}

type RawList = { version: string; links: RawLink[] }

function toList(linked: RawList): LinkedList {
  return { version: linked.version, links: linkViews(linked.links) }
}

async function listOf(call: Promise<{ linked: RawList | null }>): Promise<LinkedList | null> {
  const { linked } = await call
  return linked === null ? null : toList(linked)
}

export type RemoveOptions = {
  dialog: RemoveDialog
  id: string
  submit: Submit
  preview?: () => Promise<LinkedList | null>
}

async function reloadAfter(error: unknown, id: string): Promise<void> {
  if (!reloadsAfter(error)) return
  await reloadTree()
  if (!hasRecord(treeStore.roots, id)) markLinkedGone()
}

async function reloadTree(): Promise<void> {
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
  }
}

export async function removeWith(options: RemoveOptions): Promise<void> {
  let linked: LinkedList | null = null
  if (options.preview) {
    try {
      linked = await options.preview()
    } catch (error) {
      notifyError(error)
      return
    }
  }
  const submit: Submit = async (version, choices) => {
    try {
      return await options.submit(version, choices)
    } catch (error) {
      await reloadAfter(error, options.id)
      throw error
    }
  }
  const saved = await openLinked({
    title: options.dialog.title,
    text: options.dialog.text,
    parts: options.dialog.parts,
    requireName: options.dialog.requireName ?? null,
    confirmLabel: TEXT.delete,
    confirmVariant: 'danger',
    linked,
    submit,
  })
  if (saved) await reloadTree()
}

export function removeNode(node: TreeNode): Promise<void> {
  const dialog = removeDialog(node)
  if (node.kind === 'entity') {
    return removeWith({
      dialog,
      id: node.id,
      preview: () => listOf(entity.delete({ id: node.id, preview: true, version: '', choices: [] })),
      submit: (version, choices) => listOf(entity.delete({ id: node.id, preview: false, version, choices })),
    })
  }
  return removeWith({ dialog, id: node.id, submit: async () => { await deleteCall(node); return null } })
}

export function removeDto(id: string, dialog: RemoveDialog): Promise<void> {
  return removeWith({
    dialog,
    id,
    preview: () => listOf(dto.delete({ id, preview: true, version: '', choices: [] })),
    submit: (version, choices) => listOf(dto.delete({ id, preview: false, version, choices })),
  })
}

export function removePlain(id: string, dialog: RemoveDialog, run: () => Promise<unknown>): Promise<void> {
  return removeWith({ dialog, id, submit: async () => { await run(); return null } })
}

export async function runCreate(item: CreateAction): Promise<void> {
  createDialog.request = item.request
}
