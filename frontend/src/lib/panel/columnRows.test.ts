import { describe, expect, it } from 'vitest'
import type { TreeAttribute } from '../../api/response/tree'
import { canRemove, columnRows, createColumnBody, fkTableOptions, rowInactive, rowTypeOptions, typeLocked } from './columnRows'

function column(name: string, type: string, extra: Partial<TreeAttribute> = {}): TreeAttribute {
  return { default_name: false,
    id: name, name_db: name, type, length: 0, error: '', default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, missing: [],
    ...extra,
  }
}

describe('columnRows', () => {
  it('длина показывается только у string (FAQ 10)', () => {
    const rows = columnRows([column('title', 'string'), column('count', 'int')])
    expect(rows.map((r) => r.showLength)).toEqual([true, false])
  })

  it('строка PK — isPk: без удаления и без NULL/Default, тип из int/uuid', () => {
    const [pk, plain] = columnRows([column('id', 'int', { pk_row: true }), column('title', 'string')])
    expect(pk.isPk).toBe(true)
    expect(plain.isPk).toBe(false)
    expect(rowTypeOptions(pk, ['int', 'uuid', 'string', 'fk'])).toEqual(['int', 'uuid'])
    expect(rowTypeOptions(plain, ['int', 'uuid', 'string', 'fk'])).toEqual(['int', 'uuid', 'string', 'fk'])
  })

  it('FK-строка — isFk и без длины', () => {
    const [fk] = columnRows([column('user_id', 'fk', { fk_table: 'user', fk_column: 'id', fk_type: 'integer' })])
    expect(fk.isFk).toBe(true)
    expect(fk.showLength).toBe(false)
  })
})

describe('fkTableOptions', () => {
  it('список содержит текущую таблицу и пустой выбор для черновика', () => {
    const options = fkTableOptions(['user', 'post'], 'post')
    expect(options).toContain('post')
    expect(options[0]).toBe('')
  })

  it('значение вне списка таблиц тоже попадает в варианты', () => {
    expect(fkTableOptions(['user'], 'gone')).toContain('gone')
  })
})

describe('createColumnBody', () => {
  it('новая колонка — с переданным типом и пустым именем: имя подбирает бэкенд (FAQ 4, TASK 12)', () => {
    const body = createColumnBody('ent', 'new-id', 'int')
    expect(body).toMatchObject({ entity_id: 'ent', id: 'new-id', name_db: '', type: 'int', length: 0 })
  })
})

describe('columnRows: связка (FAQ 28, 40, 41)', () => {
  it('связующая колонка (link) — без удаления и с заблокированным типом', () => {
    const [link] = columnRows([column('post_id', 'fk', { link: true, fk_table: 'post' })])
    expect(link.isLink).toBe(true)
    expect(canRemove(link)).toBe(false)
    expect(typeLocked(link)).toBe(true)
  })

  it('обычная колонка — удаляется, тип редактируется', () => {
    const [plain] = columnRows([column('title', 'string')])
    expect(canRemove(plain)).toBe(true)
    expect(typeLocked(plain)).toBe(false)
  })

  it('строка PK связки — переключатель «Включить», выключенная строка неактивна целиком', () => {
    const [on] = columnRows([column('id', 'int', { pk_row: true, primary_key: true })], true)
    const [off] = columnRows([column('id', 'int', { pk_row: true, primary_key: false })], true)
    expect(on.isPkToggle).toBe(true)
    expect(rowInactive(on)).toBe(false)
    expect(off.isPkToggle).toBe(true)
    expect(rowInactive(off)).toBe(true)
  })

  it('строка PK обычной таблицы — без переключателя', () => {
    const [pk] = columnRows([column('id', 'int', { pk_row: true, primary_key: true })], false)
    expect(pk.isPkToggle).toBe(false)
  })
})
