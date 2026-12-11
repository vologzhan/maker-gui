import type { AttributeCreate } from '../../api/request/attribute'
import type { TreeAttribute } from '../../api/response/tree'
import { typeDefault } from './columnDefault'
import { hasNameEdit, nameInput } from '../names'

export interface ColumnRow {
  attribute: TreeAttribute
  isPk: boolean
  isPkToggle: boolean
  showLength: boolean
  isFk: boolean
  isLink: boolean
}

export const pkTypes = ['int', 'uuid']

export function columnRows(attributes: TreeAttribute[], m2m = false): ColumnRow[] {
  return attributes.map((attribute) => ({
    attribute,
    isPk: attribute.pk_row,
    isPkToggle: attribute.pk_row && m2m,
    showLength: attribute.type === 'string',
    isFk: attribute.type === 'fk',
    isLink: attribute.link,
  }))
}

export function canRemove(row: ColumnRow): boolean {
  return !row.isPk && !row.isLink
}

export function typeLocked(row: ColumnRow): boolean {
  return row.isLink
}

export function rowInactive(row: ColumnRow): boolean {
  return row.isPkToggle && !row.attribute.primary_key
}

export function uniqueByKey(row: ColumnRow): boolean {
  return row.isPk && row.attribute.primary_key
}

function fkDefaultName(a: TreeAttribute): string | null {
  const name = `${a.fk_table}_${a.fk_column}`
  return a.default_name && a.type === 'fk' && a.fk_table !== '' && a.fk_column !== '' && a.name_db === name ? name : null
}

export function columnNameInput(a: TreeAttribute): string {
  return fkDefaultName(a) ?? nameInput(a.default_name, a.name_db)
}

export function columnNameEdit(a: TreeAttribute, value: string): boolean {
  return value !== fkDefaultName(a) && hasNameEdit(a.default_name, value)
}

export function typeLabel(type: string): string {
  return type === 'fk' ? 'FK' : type
}

const pkTypeLabels: Record<string, string> = { int: 'PK serial', uuid: 'PK uuid' }

export function rowTypeLabel(row: ColumnRow): (type: string) => string {
  if (row.isPk) return (type) => pkTypeLabels[type] ?? type
  const { type, fk_table, fk_type } = row.attribute
  if (type === 'fk' && fk_table !== '' && fk_type !== '') return (t) => (t === 'fk' ? `FK ${fk_type}` : typeLabel(t))
  return typeLabel
}

export function rowTypeOptions(row: ColumnRow, columnTypes: string[]): string[] {
  return row.isPk ? pkTypes : columnTypes
}

export function fkTableOptions(tables: string[], value: string): string[] {
  const options = [...tables]
  if (value !== '' && !options.includes(value)) options.push(value)

  return options
}

export const timestampColumns = [
  { name: 'created_at', nullable: false },
  { name: 'updated_at', nullable: true },
  { name: 'deleted_at', nullable: true },
] as const

export type TimestampColumn = (typeof timestampColumns)[number]

export function hasColumn(attributes: TreeAttribute[], name: string): boolean {
  return attributes.some((a) => a.name_db === name)
}

export function timestampColumnBody(entityId: string, id: string, column: TimestampColumn): AttributeCreate {
  return {
    ...createColumnBody(entityId, id, 'datetime'),
    name_db: column.name,
    nullable: column.nullable,
    default: typeDefault('datetime', column.nullable),
  }
}

export function createColumnBody(entityId: string, id: string, type: string): AttributeCreate {
  return {
    entity_id: entityId, id, name_db: '', type, length: 0, default: '', fk_table: '',
    nullable: false, primary_key: false, unique: false,
  }
}
