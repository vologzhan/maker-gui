import type { AttributeCreate } from '../../api/request/attribute'
import type { TreeAttribute } from '../../api/response/tree'
import { typeDefault } from './columnDefault'

export interface ColumnRow {
  attribute: TreeAttribute
  isPk: boolean
  showLength: boolean
  isFk: boolean
  isEk: boolean
  isRef: boolean
  isLink: boolean
}

export const pkTypes = ['int', 'uuid']

export function columnRows(attributes: TreeAttribute[]): ColumnRow[] {
  return attributes.map((attribute) => ({
    attribute,
    isPk: attribute.pk_row,
    showLength: attribute.type === 'string',
    isFk: attribute.type === 'fk',
    isEk: attribute.type === 'ek',
    isRef: attribute.type === 'fk' || attribute.type === 'ek',
    isLink: attribute.link,
  }))
}

export function canRemove(row: ColumnRow): boolean {
  return !row.isPk && !row.isLink && !row.attribute.primary_key
}

export function typeLocked(row: ColumnRow): boolean {
  return row.isLink
}

const TYPE_LABELS: Record<string, string> = { fk: 'FK', ek: 'EK' }

export function typeLabel(type: string): string {
  return TYPE_LABELS[type] ?? type
}

const pkTypeLabels: Record<string, string> = { int: 'PK serial', uuid: 'PK uuid' }

export function rowTypeLabel(row: ColumnRow): (type: string) => string {
  if (row.isPk) return (type) => pkTypeLabels[type] ?? type
  const { type, fk_table, fk_type, ek_table, ek_type } = row.attribute
  if (type === 'fk' && fk_table !== '' && fk_type !== '') return (t) => (t === 'fk' ? `FK ${fk_type}` : typeLabel(t))
  if (type === 'ek' && ek_table !== '' && ek_type !== '') return (t) => (t === 'ek' ? `EK ${ek_type}` : typeLabel(t))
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
    ek_service: '',
    ek_table: '',
    entity_id: entityId, id, name_db: '', type, length: 0, default: '', fk_table: '',
    nullable: false, primary_key: false, unique: false,
  }
}

export function fkNameFollows(name: string, prevTable: string, prevPk: string): boolean {
  return name === '' || (prevTable !== '' && name === `${prevTable}_${prevPk}`)
}
