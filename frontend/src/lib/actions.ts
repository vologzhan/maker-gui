import { client } from '../api/controller/client'
import type * as request from '../api/request'
import { controller } from '../api/controller/controller'
import { endpoint } from '../api/controller/endpoint'
import { dto } from '../api/controller/dto'
import { dtoFile } from '../api/controller/dto-file'
import { entity } from '../api/controller/entity'
import { savedName, savedNodeName } from './savedName'
import { service } from '../api/controller/service'
import { HttpError, type FieldError } from '../api/http'
import type { TreeClient, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeService } from '../api/response/tree'
import { clientBody, endpointSettingsBody, type ClientChange, type EndpointSettings } from './clients'
import { attributeUpdate, controllerUpdate, endpointUpdate, entityUpdate, fieldUpdate, serviceUpdate, type AttributeChange, type FieldChange } from './panel/requests'
import type { M2mBody } from './panel/m2mRow'
import type { EntityUpdate } from '../api/request/entity'
import { attribute } from '../api/controller/attribute'
import { field } from '../api/controller/field'
import type { TreeAttribute } from '../api/response/tree'
import { attributeDialog, linkTableDialog, renameTableDialog, type WriteDialog, type WriteInfo } from './writeDialog'
import { createFieldBody } from './panel/fieldRows'
import { errorsOf } from './ui/fieldErrors'
import { addProps, noun, TEXT, type ItemKind } from './dictionary'
import { linkViews, noteViews, type RawLink, type RawNote } from './linkedView'
import { markLinkedGone, openLinked, type LinkChoice, type LinkedList, type Submit } from './linkedChange.svelte'
import { Cancelled } from './autosave'
import type { Named } from './savedName'
import { removeDialog, type RemoveDialog } from './removeDialog'
import { MANUAL_SOURCE, NEW_FILE, type NodeCreateKind, type CreateRequest, type CreateValues } from './createDialog'
import { createDialog } from './createDialog.svelte'
import { treeStore } from './state.svelte'
import { flatten, hasRecord, isClientSection, resolveSelection, type DtoSection, type NodeKind, type TreeNode } from './tree'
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
  dtoSection: 'file',
}

export function createItem(kind: NodeCreateKind, anchor: TreeNode): CreateAction {
  return { ...addProps(kind), op: 'create', request: { kind, anchor } }
}

export function runAction(action: CreateAction | RunAction): unknown {
  if (action.op === 'create') return runCreate(action)
  return action.run()
}

export function sectionCreates(node: TreeNode): CreateAction[] {
  if (isClientSection(node)) return [createItem('dto', node)]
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
  if (request.kind === 'client') {
    if (values.source === MANUAL_SOURCE) return client.create({ service_id: anchor.id, id, name, url: values.url, draft: false })
    return client.create({ service_id: anchor.id, id, name, source_id: values.source, url: values.url, draft: false })
  }
  switch (request.kind) {
    case 'controller':
      return controller.create({ service_id: anchor.id, id, name, path, draft: false })
    case 'entity':
      return entity.create({ service_id: anchor.id, id, name, link_tables: values.m2m ? [...values.links] : [], draft: false })
    case 'endpoint':
      return endpoint.create({ controller_id: anchor.id, id, name, method, path, draft: false })
    case 'file':
      return dtoFile.create({ service_id: anchor.id, id, section: anchor.section ?? '', name, draft: false })
    case 'dto':
      return dto.create({ file_id: anchor.id, id, name, draft: false })
    case 'field':
      return field.create({ ...createFieldBody(anchor.id, id, values.type, values.dtoId, request.sources), name, draft: false })
    case 'endpointDto': {
      const created = values.file === NEW_FILE
      return dto.createForEndpoint({
        endpoint_id: anchor.id,
        id,
        section: request.section,
        name,
        file_id: created ? crypto.randomUUID() : values.file,
        file_name: created ? values.fileName : '',
      })
    }
  }
}

export async function suggestDtoName(anchor: TreeNode, section: DtoSection): Promise<string> {
  const { name } = await dto.name({ endpoint_id: anchor.id, section })
  return name
}

function openKey(request: CreateRequest, id: string): string | null {
  switch (request.kind) {
    case 'endpointDto':
      return null
    case 'service':
      return `service:${id}`
    case 'file':
      return `dtoFile:${id}`
    case 'field':
      return request.anchor.key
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
  const key = openKey(request, id)
  if (key === null) return
  const node = resolveSelection(treeStore.roots, { key, path: [] })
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

type RawList = { version: string; links: RawLink[]; endpoints?: RawNote[]; manual?: RawNote[]; external?: RawNote[] }

type WriteResult = {
  errors?: FieldError[]
  linked: (RawList & WriteInfo) | null
}

export async function writeLinked<R extends WriteResult>(
  send: (version: string, choices: LinkChoice[]) => Promise<R>,
  dialog: (linked: NonNullable<R['linked']>) => WriteDialog,
  id: string,
  quietWhenEmpty = false,
): Promise<{ errors: FieldError[] }> {
  const first = await send('', [])
  if (first.linked === null || (quietWhenEmpty && isEmptyList(first.linked) && !dialog(first.linked).warning)) return { errors: first.errors ?? [] }
  const current = currentService(id)
  const saved = await openLinked({
    ...dialog(first.linked),
    linked: toList(first.linked, current),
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
      return next.linked === null ? null : { ...toList(next.linked, current), texts: dialog(next.linked) }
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

function isEmptyList(linked: RawList): boolean {
  return linked.links.length === 0 && (linked.endpoints ?? []).length === 0 && (linked.manual ?? []).length === 0 && (linked.external ?? []).length === 0
}

export function renameWith<R extends WriteResult>(
  kind: ItemKind,
  from: string,
  to: string,
  id: string,
  send: (version: string, choices: LinkChoice[]) => Promise<R>,
): Promise<{ errors: FieldError[] }> {
  return writeLinked(send, () => ({ title: TEXT.renameTitle(noun(kind), from, to), text: '', confirmLabel: TEXT.rename }), id, true)
}

export function renameService(d: TreeService, name: string): Promise<{ errors: FieldError[] }> {
  return renameWith('service', savedName(d), name, d.id, (version, choices) => service.update({ ...serviceUpdate(d, { name }), version, choices }))
}

export function renameClient(d: TreeClient, name: string): Promise<{ errors: FieldError[] }> {
  return renameWith('client', savedName(d), name, d.id, (version, choices) => client.update({ ...clientBody(d, { name }), version, choices }))
}

export function writeClient(d: TreeClient, change: ClientChange): Promise<{ errors: FieldError[] }> {
  return writeChange('client', savedName(d), d.id, (version, choices) => client.update({ ...clientBody(d, change), version, choices }))
}

export function writeEndpointSettings(method: TreeEndpoint, change: EndpointSettings): Promise<{ errors: FieldError[] }> {
  return writeChange('endpoint', savedName(method), method.id, (version, choices) => endpoint.update({ ...endpointSettingsBody(method, change), version, choices }))
}

export function selectClient(node: TreeNode, items: request.ClientItem[]): Promise<void> {
  return mutate(() => client.selection({ id: node.id, items }), node.key)
}

export function refreshClient(node: TreeNode): Promise<void> {
  return mutate(() => client.refresh({ id: node.id }), node.key)
}

export function writeField(d: TreeField, change: FieldChange): Promise<{ errors: FieldError[] }> {
  const body = fieldUpdate(d, change)
  const send = (version: string, choices: LinkChoice[]) => field.update({ ...body, version, choices })
  return change.name === undefined ? writeChange('field', savedName(d), d.id, send) : renameWith('field', savedName(d), change.name, d.id, send)
}

export function writeChange<R extends WriteResult>(
  kind: ItemKind,
  name: string,
  id: string,
  send: (version: string, choices: LinkChoice[]) => Promise<R>,
): Promise<{ errors: FieldError[] }> {
  return writeLinked(send, () => ({ title: TEXT.changeItemTitle(noun(kind), name), text: '', confirmLabel: TEXT.change }), id, true)
}

export function renameItem(node: TreeNode, name: string): Promise<unknown> {
  const from = savedNodeName(node)
  switch (node.kind) {
    case 'service':
      return renameService(node.data as TreeService, name)
    case 'client':
      return renameClient(node.data as TreeClient, name)
    case 'entity':
      return renameEntity(node.data as TreeEntity, name)
    case 'controller':
      return renameWith('controller', from, name, node.id, (version, choices) =>
        controller.update({ ...controllerUpdate(node.data as TreeController, { name }), version, choices }))
    case 'endpoint':
      return renameWith('endpoint', from, name, node.id, (version, choices) =>
        endpoint.update({ ...endpointUpdate(node.data as TreeEndpoint, { name }), version, choices }))
    case 'dtoFile':
      return renameWith('file', from, name, node.id, (version, choices) => dtoFile.update({ id: node.id, name, version, choices }))
    case 'dto':
      return renameWith('dto', from, name, node.id, (version, choices) =>
        dto.update({ id: node.id, name, file_id: node.parent?.id ?? '', version, choices }))
    default:
      return Promise.resolve()
  }
}

export async function renameNode(node: TreeNode, name: string): Promise<void> {
  await mutate(() => renameItem(node, name), node.key)
}

function currentService(id: string): string {
  const node = flatten(treeStore.roots).find((n) => n.id === id)
  for (let up = node ?? null; up !== null; up = up.parent) {
    if (up.kind === 'service') return (up.data as TreeService).name
  }
  return ''
}

function toList(linked: RawList, current: string): LinkedList {
  return {
    version: linked.version,
    links: linkViews(linked.links, current),
    notes: [
      ...noteViews(linked.endpoints ?? [], 'emptied', current),
      ...noteViews(linked.manual ?? [], 'manual', current),
      ...noteViews(linked.external ?? [], 'external', current),
    ],
  }
}

async function listOf(call: Promise<{ linked: RawList | null }>, id: string): Promise<LinkedList | null> {
  const { linked } = await call
  return linked === null ? null : toList(linked, currentService(id))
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

type LinkedCall = (preview: boolean, version: string, choices: LinkChoice[]) => Promise<{ linked: RawList | null }>

function removeLinked(id: string, dialog: RemoveDialog, call: LinkedCall): Promise<void> {
  return removeWith({
    dialog,
    id,
    preview: () => listOf(call(true, '', []), id),
    submit: (version, choices) => listOf(call(false, version, choices), id),
  })
}

export function removeField(id: string, dialog: RemoveDialog): Promise<void> {
  return removeLinked(id, dialog, (preview, version, choices) => field.delete({ id, preview, version, choices }))
}

export function removeDto(id: string, dialog: RemoveDialog): Promise<void> {
  return removeLinked(id, dialog, (preview, version, choices) => dto.delete({ id, preview, version, choices }))
}

export function removeNode(node: TreeNode): Promise<void> {
  const dialog = removeDialog(node)
  const { id } = node
  switch (node.kind) {
    case 'entity':
      return removeLinked(id, dialog, (preview, version, choices) => entity.delete({ id, preview, version, choices }))
    case 'controller':
      return removeLinked(id, dialog, (preview, version, choices) => controller.delete({ id, preview, version, choices }))
    case 'dtoFile':
      return removeLinked(id, dialog, (preview, version, choices) => dtoFile.delete({ id, preview, version, choices }))
    case 'dto':
      return removeDto(id, dialog)
    case 'endpoint':
      return removeLinked(id, dialog, (preview, version, choices) => endpoint.delete({ id, preview, version, choices }))
    case 'service':
      return removeLinked(id, dialog, (preview, version, choices) => service.delete({ id, preview, version, choices }))
    case 'client':
      return removePlain(id, dialog, () => client.delete({ id }))
    default:
      return removeWith({ dialog, id, submit: async () => null })
  }
}

export function removePlain(id: string, dialog: RemoveDialog, run: () => Promise<unknown>): Promise<void> {
  return removeWith({ dialog, id, submit: async () => { await run(); return null } })
}

export async function runCreate(item: CreateAction): Promise<void> {
  createDialog.request = item.request
}
