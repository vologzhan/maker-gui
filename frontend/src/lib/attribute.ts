import type { Attribute, AttributeData, Entity } from './api'
import { nameError } from './names'

export const KINDS = ['string', 'int', 'bool', 'json', 'datetime', 'uuid', 'serial', 'many-to-one', 'one-to-one', 'custom'] as const
export type Kind = (typeof KINDS)[number]

export const KIND_LABELS: Record<Kind, string> = {
  string: 'string',
  int: 'int',
  bool: 'bool',
  json: 'json',
  datetime: 'datetime',
  uuid: 'uuid',
  serial: 'serial',
  'many-to-one': 'many-to-one (FK)',
  'one-to-one': 'one-to-one (FK)',
  custom: 'другой тип…',
}

/** Типы, допустимые для первичного ключа. */
export const PK_KINDS: Kind[] = ['serial', 'uuid', 'one-to-one']

export const isFk = (kind: Kind) => kind === 'many-to-one' || kind === 'one-to-one'

/** Состояние формы колонки: логический тип вместо type_db. */
export interface AttrForm {
  nameDb: string
  kind: Kind
  /** длина varchar; 0 — text */
  length: number
  /** type_db для kind = custom */
  customType: string
  nullable: boolean
  primaryKey: boolean
  default: string
  fkTable: string
}

export function emptyForm(): AttrForm {
  return { nameDb: '', kind: 'string', length: 255, customType: '', nullable: false, primaryKey: false, default: '', fkTable: '' }
}

export function toForm(a: Attribute): AttrForm {
  const form: AttrForm = {
    ...emptyForm(),
    nameDb: a.name_db,
    nullable: a.nullable,
    primaryKey: a.primary_key,
    default: a.default,
    fkTable: a.fk_table,
    length: 0,
  }

  if (a.fk_type === 'many-to-one' || a.fk_type === 'one-to-one') {
    form.kind = a.fk_type
    return form
  }

  const varchar = /^varchar\((\d+)\)$/.exec(a.type_db)
  if (varchar) return { ...form, kind: 'string', length: Number(varchar[1]) }

  switch (a.type_db) {
    case 'text':
      return { ...form, kind: 'string', length: 0 }
    case 'timestamp(0)':
      return { ...form, kind: 'datetime' }
    case 'int':
    case 'bool':
    case 'json':
    case 'uuid':
    case 'serial':
      return { ...form, kind: a.type_db }
    default:
      return { ...form, kind: 'custom', customType: a.type_db }
  }
}

/** Тип FK-колонки — тип первичного ключа таблицы, на которую она ссылается. */
export function fkTypeDb(fkTable: string, entities: Entity[]): string {
  const target = entities.find((e) => e.name_db === fkTable)
  const pk = target?.attributes.find((a) => a.primary_key)
  return pk?.type_db === 'uuid' ? 'uuid' : 'int'
}

export function typeDb(form: AttrForm, entities: Entity[]): string {
  switch (form.kind) {
    case 'string':
      return form.length > 0 ? `varchar(${form.length})` : 'text'
    case 'datetime':
      return 'timestamp(0)'
    case 'many-to-one':
    case 'one-to-one':
      return fkTypeDb(form.fkTable, entities)
    case 'custom':
      return form.customType.trim()
    default:
      return form.kind
  }
}

export function toData(form: AttrForm, entities: Entity[]): AttributeData {
  const fk = isFk(form.kind)
  return {
    name_db: form.nameDb,
    type_db: typeDb(form, entities),
    default: form.default,
    fk_table: fk ? form.fkTable : '',
    fk_type: fk ? form.kind : '',
    nullable: form.primaryKey ? false : form.nullable,
    primary_key: form.primaryKey,
  }
}

/** Ошибки формы по полям; пустой объект — можно сохранять. */
export function formErrors(form: AttrForm): Partial<Record<'nameDb' | 'kind' | 'fkTable' | 'customType', string>> {
  const errors: Partial<Record<'nameDb' | 'kind' | 'fkTable' | 'customType', string>> = {}
  const name = nameError(form.nameDb)
  if (name) errors.nameDb = name
  if (form.primaryKey && !PK_KINDS.includes(form.kind)) errors.kind = 'PK: serial, uuid или one-to-one'
  if (isFk(form.kind) && !form.fkTable) errors.fkTable = 'выберите таблицу'
  if (form.kind === 'custom' && !form.customType.trim()) errors.customType = 'укажите тип'
  return errors
}

/** Значение по умолчанию, подходящее типу (как в прежнем интерфейсе). */
export function defaultByKind(form: AttrForm): string {
  if (form.nullable) return 'null'
  switch (form.kind) {
    case 'string':
      return "''"
    case 'int':
      return '0'
    case 'bool':
      return 'false'
    case 'json':
      return "'{}'"
    case 'datetime':
      return 'now()'
    case 'uuid':
      return 'uuid_generate_v4()'
    default:
      return ''
  }
}

export interface Preset {
  label: string
  form: AttrForm
}

export function presets(existing: string[], hasPk: boolean): Preset[] {
  const all: Preset[] = [
    { label: 'id serial', form: { ...emptyForm(), nameDb: 'id', kind: 'serial', primaryKey: true, length: 0 } },
    { label: 'uuid', form: { ...emptyForm(), nameDb: 'uuid', kind: 'uuid', primaryKey: true, default: 'uuid_generate_v4()', length: 0 } },
    { label: 'created_at', form: { ...emptyForm(), nameDb: 'created_at', kind: 'datetime', default: 'now()', length: 0 } },
    { label: 'updated_at', form: { ...emptyForm(), nameDb: 'updated_at', kind: 'datetime', nullable: true, default: 'null', length: 0 } },
    { label: 'deleted_at', form: { ...emptyForm(), nameDb: 'deleted_at', kind: 'datetime', nullable: true, default: 'null', length: 0 } },
  ]

  return all.filter((p) => !existing.includes(p.form.nameDb) && !(p.form.primaryKey && hasPk))
}

export function sameForm(a: AttrForm, b: AttrForm): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}
