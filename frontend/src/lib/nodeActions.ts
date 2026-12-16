import { service } from '../api/controller/service'
import type { TreeEntity, TreeService } from '../api/response/tree'
import {
  createItem,
  saveOrReport,
  sectionCreates,
  serviceCreateAction,
  type CreateAction,
  type MenuItem,
  type RunAction,
} from './actions'
import { clientSources } from './clients'
import { treeStore } from './state.svelte'
import { composeStore } from './compose.svelte'
import { ENTITY, TEXT, addProps, type ItemKind } from './dictionary'
import { applyMigration, migrationError, migrationOf } from './migration'
import { migrationBusy } from './migrationErrors.svelte'
import { hasColumn, timestampColumns } from './panel/columnRows'
import { addColumn, addDraftController, addDraftEndpoint, addDraftEntity, addDraftFile, addDraftService, addDto, addField, addTimestampColumn } from './panel/create'
import { apiArea, dtoSelectGroups, queryOnly } from './panel/fieldRows'
import { defaultSources } from './fieldType'
import { savedNodeName } from './savedName'
import { isManualClient, type TreeNode } from './tree'

export type MenuGroup = { title: string | null; items: MenuItem[] }

function plain(text: string, page: TreeNode | null, run: () => unknown, disabled = false): RunAction {
  return { op: 'run', style: 'plain', text, label: text, page, disabled, run }
}

function add(props: { text: string; label: string }, page: TreeNode, run: () => unknown): RunAction {
  return { op: 'run', style: 'add', ...props, page, run }
}

function draftAdd(kind: ItemKind, run: () => unknown): RunAction {
  return { op: 'run', style: 'add', ...addProps(kind), page: null, run }
}

export function serviceDraftAction(): RunAction {
  return draftAdd('service', () => addDraftService())
}

export function sectionDraftCreates(node: TreeNode): RunAction[] {
  const section = node.section
  if (node.kind === 'services') return [serviceDraftAction()]
  if (node.kind === 'controllers') return [draftAdd('controller', () => addDraftController(node.id))]
  if (node.kind === 'entities') return [draftAdd('entity', () => addDraftEntity(node.id))]
  if (node.kind === 'dtoSection' && section !== null) return [draftAdd('file', () => addDraftFile(node.id, section))]
  return []
}

export function endpointDraftAction(node: TreeNode): RunAction {
  return draftAdd('endpoint', () => addDraftEndpoint(node.id))
}

export function reloadAction(): RunAction {
  return plain(TEXT.reloadFromDisk, null, () => saveOrReport(() => service.reload()))
}

function composeActions(node: TreeNode): RunAction[] {
  const busy = composeStore.of(node.id).busy || migrationBusy[node.id] === true
  return [
    plain(TEXT.composeUp, node, () => composeStore.up(node.id), busy),
    plain(TEXT.composeDown, node, () => composeStore.down(node.id), busy),
    plain(TEXT.refresh, node, () => composeStore.refresh(node.id), busy),
  ]
}

function migrateAction(node: TreeNode, fromMenu: boolean): RunAction {
  const idle = migrationOf(node) === null && migrationError(node) === undefined
  return plain(TEXT.applyMigrations, null, () => applyMigration(node, fromMenu), idle || migrationBusy[node.id] === true)
}

export function clientCreates(node: TreeNode): CreateAction[] {
  const sources = clientSources(treeStore.roots, node.parent)
  return [{ ...addProps('client'), op: 'create', request: { kind: 'client', anchor: node, sources } }]
}

export function endpointCreate(node: TreeNode): CreateAction {
  return createItem('endpoint', node)
}

export function dtoCreateAction(node: TreeNode): CreateAction {
  return createItem('dto', node)
}

export function dtoAction(node: TreeNode): RunAction {
  return add(addProps('dto'), node, () => addDto(node.id))
}

export function columnActions(node: TreeNode): RunAction[] {
  const attributes = (node.data as TreeEntity).attributes
  return [
    add(addProps('column'), node, () => addColumn(node.id)),
    ...timestampColumns
      .filter((c) => !hasColumn(attributes, c.name))
      .map((c): RunAction => ({ ...add(addProps('column', c.name), node, () => addTimestampColumn(node.id, c)), style: 'add-muted' })),
  ]
}

function fieldContext(node: TreeNode) {
  const area = apiArea(node)
  const section = node.section
  if (node.kind !== 'dto' || !area || section === null) return null
  return { sources: defaultSources(section, queryOnly(node)), groups: dtoSelectGroups(node, section) }
}

export function fieldCreateAction(node: TreeNode): CreateAction | null {
  const context = fieldContext(node)
  return context ? { ...addProps('field'), op: 'create', request: { kind: 'field', anchor: node, ...context } } : null
}

export function fieldAction(node: TreeNode): RunAction | null {
  const context = fieldContext(node)
  return context ? add(addProps('field'), node, () => addField(node.id, context.sources)) : null
}

function editItems(node: TreeNode): MenuItem[] {
  if (node.menu === 'none') return []
  return [
    { op: 'rename', text: TEXT.rename, label: TEXT.rename, node },
    { op: 'delete', text: TEXT.delete, label: TEXT.delete, node },
  ]
}

export function dockerGroup(node: TreeNode): MenuGroup {
  const data = node.data as TreeService
  return { title: TEXT.docker, items: data.has_docker ? composeActions(node) : [] }
}

export function migrationGroup(node: TreeNode, fromMenu = true): MenuGroup {
  const data = node.data as TreeService
  return { title: TEXT.migration, items: data.has_migrations ? [migrateAction(node, fromMenu)] : [] }
}

function serviceGroups(node: TreeNode): MenuGroup[] {
  return [migrationGroup(node), dockerGroup(node), { title: ENTITY.service.one, items: editItems(node) }]
}

function groupsOf(node: TreeNode): MenuGroup[] {
  switch (node.kind) {
    case 'services':
      return [{ title: null, items: [serviceCreateAction(), reloadAction()] }]
    case 'api':
      return []
    case 'controllers':
    case 'entities':
    case 'dtoSection':
      return [{ title: null, items: sectionCreates(node) }]
    case 'clients':
      return [{ title: null, items: clientCreates(node) }]
    case 'client':
      return [
        { title: null, items: isManualClient(node) ? [endpointCreate(node)] : [] },
        { title: null, items: editItems(node) },
      ]
    case 'service':
      return serviceGroups(node)
    case 'controller':
      return [
        { title: null, items: [endpointCreate(node)] },
        { title: null, items: editItems(node) },
      ]
    case 'entity':
    case 'endpoint':
      return [{ title: null, items: editItems(node) }]
    case 'dtoFile':
      return [
        { title: null, items: [dtoCreateAction(node)] },
        { title: null, items: editItems(node) },
      ]
    case 'dto':
      return [
        { title: null, items: [fieldCreateAction(node)].filter((a) => a !== null) },
        { title: null, items: editItems(node) },
      ]
  }
}

export function menuGroups(node: TreeNode): MenuGroup[] {
  return groupsOf(node).filter((g) => g.items.length > 0)
}

export function menuItems(node: TreeNode): MenuItem[] {
  return menuGroups(node).flatMap((g) => g.items)
}
