import { TEXT } from '../dictionary'
import type { EntityUpdate } from '../../api/request/entity'
import type { TreeAttribute, TreeEntity } from '../../api/response/tree'
import type { Uuid } from '../../api/types'
import { followTableName, m2mTableName, type TablePair } from '../tableName'

export const m2mPkHint = TEXT.m2mPkHint

export type LinkValues = [Uuid | null, Uuid | null]

export interface M2mSelect {
  value: Uuid | null
  options: TreeAttribute[]
  empty: boolean
  fkTable: string
}

export interface M2mRowState {
  checked: boolean
  disabled: boolean
  hint: string
  selects: [M2mSelect, M2mSelect]
}

export type M2mBody = Pick<EntityUpdate, 'id' | 'name' | 'm2m' | 'link_columns'>

const partials = new Map<Uuid, LinkValues>()

function pairFromTree(entity: TreeEntity): LinkValues | null {
  const ids = entity.attributes.filter((a) => a.link).map((a) => a.id)
  return ids.length === 2 ? [ids[0], ids[1]] : null
}

function selectionFor(entity: TreeEntity): LinkValues {
  if (pairFromTree(entity)) {
    partials.delete(entity.id)
  }
  const linked = entity.attributes.filter((a) => a.link).map((a) => a.id)
  return partials.get(entity.id) ?? [linked[0] ?? null, linked[1] ?? null]
}

function fkColumns(entity: TreeEntity): TreeAttribute[] {
  return entity.attributes.filter((a) => a.fk_table !== '' && !a.draft)
}

function currentValues(entity: TreeEntity): LinkValues {
  return pairFromTree(entity) ?? selectionFor(entity)
}

export function m2mRowState(entity: TreeEntity): M2mRowState {
  const values = currentValues(entity)
  const fks = fkColumns(entity)
  const pkRow = entity.attributes.find((a) => a.pk_row)
  const disabled = entity.m2m && pkRow?.primary_key === false
  const selects = values.map((value, i) => {
    const other = values[1 - i]
    const picked = fks.find((a) => a.id === value)
    return {
      value,
      options: fks.filter((a) => a.id !== other),
      empty: value === null,
      fkTable: picked?.fk_table ?? '',
    }
  }) as [M2mSelect, M2mSelect]

  return { checked: entity.m2m, disabled, hint: disabled ? m2mPkHint : '', selects }
}

function tablesOf(entity: TreeEntity, values: LinkValues): TablePair {
  const table = (id: Uuid | null) => entity.attributes.find((a) => a.id === id)?.fk_table ?? ''
  return [table(values[0]), table(values[1])]
}

function linkName(entity: TreeEntity, next: LinkValues): string {
  const saved = pairFromTree(entity)
  const tables = tablesOf(entity, next)
  if (saved) return followTableName(entity.name, tablesOf(entity, saved), tables)
  return entity.name === '' ? m2mTableName(tables) : entity.name
}

export function pickLinkColumn(entity: TreeEntity, index: 0 | 1, column: Uuid): M2mBody | null {
  const next: LinkValues = [...currentValues(entity)]
  next[index] = column
  if (next[0] !== null && next[1] !== null) {
    partials.delete(entity.id)
    return { id: entity.id, name: linkName(entity, next), m2m: true, link_columns: [next[0], next[1]] }
  }
  partials.set(entity.id, next)
  return null
}

export function toggleM2m(entity: TreeEntity, checked: boolean): M2mBody {
  partials.delete(entity.id)
  return { id: entity.id, name: entity.name, m2m: checked, link_columns: [] }
}
