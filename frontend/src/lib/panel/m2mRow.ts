import { savedName } from '../savedName'
import type { EntityUpdate } from '../../api/request/entity'
import type { TreeAttribute, TreeEntity } from '../../api/response/tree'
import type { Uuid } from '../../api/types'
import { TEXT } from '../dictionary'
import { followTableName, m2mTableName, type TablePair } from '../tableName'
import type { SelectGroup } from '../ui/selectGroup'

export type LinkPick = { column: Uuid } | { table: string }
export type LinkValues = [LinkPick | null, LinkPick | null]

export interface M2mSelect {
  value: string
  groups: SelectGroup[]
  empty: boolean
  fkTable: string
}

export interface M2mRowState {
  checked: boolean
  selects: [M2mSelect, M2mSelect]
}

export type M2mBody = Pick<EntityUpdate, 'id' | 'name' | 'm2m' | 'link_columns' | 'link_tables'>

const TABLE = 'table:'
const COLUMN = 'column:'

const partials = new Map<Uuid, LinkValues>()

export function pickValue(pick: LinkPick | null): string {
  if (pick === null) return ''
  return 'table' in pick ? TABLE + pick.table : COLUMN + pick.column
}

function parsePick(value: string): LinkPick {
  const table = pickedTable(value)
  return table !== null ? { table } : { column: value.slice(COLUMN.length) }
}

export function pickedTable(value: string): string | null {
  return value.startsWith(TABLE) ? value.slice(TABLE.length) : null
}

function savedValues(entity: TreeEntity): LinkValues {
  const pending = [...entity.link_columns.map((column) => ({ column })), ...entity.link_tables.map((table) => ({ table }))]
  const picks = pending.length === 2 ? pending : entity.attributes.filter((a) => a.link).map((a) => ({ column: a.id }))
  return [picks[0] ?? null, picks[1] ?? null]
}

function pairFromTree(entity: TreeEntity): LinkValues | null {
  const saved = savedValues(entity)
  return saved[1] === null ? null : saved
}

function columnOf(entity: TreeEntity, pick: LinkPick | null): TreeAttribute | undefined {
  return pick !== null && 'column' in pick ? entity.attributes.find((a) => a.id === pick.column) : undefined
}

function currentValues(entity: TreeEntity): LinkValues {
  if (pairFromTree(entity)) partials.delete(entity.id)
  const values = partials.get(entity.id) ?? savedValues(entity)
  return values.map((pick) => (pick !== null && 'column' in pick && !columnOf(entity, pick) ? null : pick)) as LinkValues
}

function fkColumns(entity: TreeEntity): TreeAttribute[] {
  return entity.attributes.filter((a) => a.type === 'fk' && a.fk_table !== '' && (!a.draft || a.errors.length === 0))
}

function tableOf(entity: TreeEntity, pick: LinkPick | null): string {
  if (pick !== null && 'table' in pick) return pick.table
  return columnOf(entity, pick)?.fk_table ?? ''
}

function selectGroups(entity: TreeEntity, tables: string[], value: LinkPick | null, other: LinkPick | null): SelectGroup[] {
  const fks = fkColumns(entity)
  const own = columnOf(entity, value)
  if (own && !fks.includes(own)) fks.push(own)
  const columns = fks.filter((a) => a.id !== columnOf(entity, other)?.id)
  const names = value !== null && 'table' in value && !tables.includes(value.table) ? [...tables, value.table] : tables
  return [
    { key: 'columns', label: TEXT.linkColumns, options: columns.map((a) => ({ value: pickValue({ column: a.id }), label: savedName(a) })) },
    { key: 'tables', label: TEXT.linkTables, options: names.map((table) => ({ value: pickValue({ table }), label: table })) },
  ].filter((group) => group.options.length > 0)
}

export function m2mRowState(entity: TreeEntity, tables: string[] = []): M2mRowState {
  const values = currentValues(entity)
  const selects = values.map((value, i) => ({
    value: pickValue(value),
    groups: selectGroups(entity, tables, value, values[1 - i]),
    empty: value === null,
    fkTable: tableOf(entity, value),
  })) as [M2mSelect, M2mSelect]

  return { checked: entity.m2m, selects }
}

function tablesOf(entity: TreeEntity, values: LinkValues): TablePair {
  return [tableOf(entity, values[0]), tableOf(entity, values[1])]
}

function linkName(entity: TreeEntity, next: LinkValues): string {
  const saved = pairFromTree(entity)
  const tables = tablesOf(entity, next)
  if (saved) return followTableName(entity.name, tablesOf(entity, saved), tables)
  return entity.name === '' ? m2mTableName(tables) : entity.name
}

export function pickLink(entity: TreeEntity, index: 0 | 1, value: string): M2mBody | null {
  const next: LinkValues = [...currentValues(entity)]
  next[index] = parsePick(value)
  if (next[0] === null || next[1] === null) {
    partials.set(entity.id, next)
    return null
  }
  partials.delete(entity.id)
  return {
    id: entity.id,
    name: linkName(entity, next),
    m2m: true,
    link_columns: next.flatMap((pick) => (pick !== null && 'column' in pick ? [pick.column] : [])),
    link_tables: next.flatMap((pick) => (pick !== null && 'table' in pick ? [pick.table] : [])),
  }
}

export function toggleM2m(entity: TreeEntity, checked: boolean): M2mBody {
  partials.delete(entity.id)
  return { id: entity.id, name: entity.name, m2m: checked, link_columns: [], link_tables: [] }
}
