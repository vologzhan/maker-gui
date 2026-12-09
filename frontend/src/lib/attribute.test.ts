import { describe, expect, it } from 'vitest'
import type { Attribute, Entity } from './api'
import { emptyForm, formErrors, presets, toData, toForm } from './attribute'
import { nameError, pluralize } from './names'

const attr = (p: Partial<Attribute>): Attribute => ({
  id: 'a',
  name_db: 'x',
  type_db: 'text',
  default: '',
  fk_table: '',
  fk_type: '',
  nullable: false,
  primary_key: false,
  ...p,
})

const entities: Entity[] = [
  { id: '1', name_db: 'user', name_plural: 'users', attributes: [attr({ name_db: 'uuid', type_db: 'uuid', primary_key: true })] },
  { id: '2', name_db: 'tag', name_plural: 'tags', attributes: [attr({ name_db: 'id', type_db: 'serial', primary_key: true })] },
]

describe('toForm / toData', () => {
  it.each([
    [attr({ type_db: 'varchar(100)' }), 'string', 'varchar(100)'],
    [attr({ type_db: 'text' }), 'string', 'text'],
    [attr({ type_db: 'timestamp(0)' }), 'datetime', 'timestamp(0)'],
    [attr({ type_db: 'serial', primary_key: true }), 'serial', 'serial'],
    [attr({ type_db: 'numeric(10,2)' }), 'custom', 'numeric(10,2)'],
  ])('%o → %s → %s', (a, kind, typeDb) => {
    const form = toForm(a)
    expect(form.kind).toBe(kind)
    expect(toData(form, entities).type_db).toBe(typeDb)
  })

  it('FK берёт тип первичного ключа целевой таблицы', () => {
    const form = { ...emptyForm(), nameDb: 'user_uuid', kind: 'many-to-one' as const, fkTable: 'user' }
    expect(toData(form, entities)).toMatchObject({ type_db: 'uuid', fk_table: 'user', fk_type: 'many-to-one' })
    expect(toData({ ...form, fkTable: 'tag' }, entities).type_db).toBe('int')
  })

  it('FK читается обратно', () => {
    const form = toForm(attr({ name_db: 'tag_id', type_db: 'int', fk_table: 'tag', fk_type: 'many-to-one' }))
    expect(form).toMatchObject({ kind: 'many-to-one', fkTable: 'tag' })
  })

  it('не FK очищает fk-поля, PK не бывает nullable', () => {
    const data = toData({ ...emptyForm(), nameDb: 'id', kind: 'serial', primaryKey: true, nullable: true, fkTable: 'tag' }, entities)
    expect(data).toMatchObject({ fk_table: '', fk_type: '', nullable: false })
  })
})

describe('formErrors', () => {
  it('проверяет имя, тип PK и таблицу FK', () => {
    expect(formErrors({ ...emptyForm(), nameDb: 'Bad' }).nameDb).toBeTruthy()
    expect(formErrors({ ...emptyForm(), nameDb: 'id', primaryKey: true, kind: 'int' }).kind).toBeTruthy()
    expect(formErrors({ ...emptyForm(), nameDb: 'tag_id', kind: 'many-to-one' }).fkTable).toBeTruthy()
    expect(formErrors({ ...emptyForm(), nameDb: 'title' })).toEqual({})
  })
})

describe('presets', () => {
  it('скрывает существующие колонки и второй PK', () => {
    const labels = presets(['created_at'], true).map((p) => p.label)
    expect(labels).toEqual(['updated_at', 'deleted_at'])
  })
})

describe('names', () => {
  it('nameError', () => {
    expect(nameError('get_active')).toBeNull()
    expect(nameError('GetActive')).toBeTruthy()
    expect(nameError('')).toBeTruthy()
  })
  it('pluralize', () => {
    expect(pluralize('product')).toBe('products')
    expect(pluralize('category')).toBe('categories')
    expect(pluralize('box')).toBe('boxes')
  })
})
