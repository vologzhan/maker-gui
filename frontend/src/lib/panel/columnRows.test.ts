import { describe, expect, it } from 'vitest'
import type { TreeAttribute } from '../../api/response/tree'
import { canRemove, columnNameEdit, hasColumn, timestampColumnBody, timestampColumns, columnNameInput, columnRows, createColumnBody, fkTableOptions, rowInactive, rowTypeLabel, rowTypeOptions, typeLabel, typeLocked, uniqueByKey } from './columnRows'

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

  it('Unique у включённого PK — отмечен и заблокирован, хотя флага нет (ключ и так уникален)', () => {
    const [pk, off, plain] = columnRows([
      column('id', 'int', { pk_row: true, primary_key: true }),
      column('id', 'int', { pk_row: true }),
      column('title', 'string', { unique: true }),
    ], true)
    expect(pk.attribute.unique).toBe(false)
    expect(uniqueByKey(pk)).toBe(true)
    expect(uniqueByKey(off)).toBe(false)
    expect(uniqueByKey(plain)).toBe(false)
  })

  it('тип fk в списке подписан как FK, остальные — как есть', () => {
    expect(typeLabel('fk')).toBe('FK')
    expect(['int', 'uuid', 'string'].map(typeLabel)).toEqual(['int', 'uuid', 'string'])
  })

  it('у строки PK типы подписаны PK serial и PK uuid, у прочих строк — как есть', () => {
    const [pk, plain] = columnRows([column('id', 'int', { pk_row: true }), column('title', 'string')])
    expect(['int', 'uuid'].map(rowTypeLabel(pk))).toEqual(['PK serial', 'PK uuid'])
    expect(['int', 'uuid', 'fk'].map(rowTypeLabel(plain))).toEqual(['int', 'uuid', 'FK'])
  })

  it('FK с выбранной таблицей подписан FK int / FK uuid по типу PK цели, без таблицы и у других типов — FK', () => {
    const [intFk, uuidFk, draft, plain] = columnRows([
      column('user_id', 'fk', { fk_table: 'user', fk_column: 'id', fk_type: 'int' }),
      column('tag_id', 'fk', { fk_table: 'tag', fk_column: 'id', fk_type: 'uuid' }),
      column('new_column', 'fk'),
      column('title', 'string'),
    ])
    expect(rowTypeLabel(intFk)('fk')).toBe('FK int')
    expect(rowTypeLabel(uuidFk)('fk')).toBe('FK uuid')
    expect(rowTypeLabel(draft)('fk')).toBe('FK')
    expect(rowTypeLabel(plain)('fk')).toBe('FK')
    expect(rowTypeLabel(intFk)('string')).toBe('string')
  })

  it('FK-строка — isFk и без длины', () => {
    const [fk] = columnRows([column('user_id', 'fk', { fk_table: 'user', fk_column: 'id', fk_type: 'integer' })])
    expect(fk.isFk).toBe(true)
    expect(fk.showLength).toBe(false)
  })
})

describe('fkTableOptions', () => {
  it('список — таблицы сервиса, без пустого варианта (у черновика select пуст за счёт скрытого варианта Field)', () => {
    expect(fkTableOptions(['user', 'post'], 'post')).toEqual(['user', 'post'])
    expect(fkTableOptions(['user', 'post'], '')).toEqual(['user', 'post'])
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

  it('строка PK связки — кнопка «enable»/«disable», выключенная строка неактивна целиком', () => {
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

describe('имя FK-колонки по умолчанию (FAQ 43)', () => {
  const fk = { type: 'fk', fk_table: 'user', fk_column: 'id', default_name: true }

  it('<таблица>_<PK> видно в поле, имя по умолчанию другое — поле пустое', () => {
    expect(columnNameInput(column('user_id', 'fk', fk))).toBe('user_id')
    expect(columnNameInput(column('new_column', 'fk', fk))).toBe('')
    expect(columnNameInput(column('new_column', 'int', { default_name: true }))).toBe('')
    expect(columnNameInput(column('owner', 'fk', { ...fk, default_name: false }))).toBe('owner')
  })

  it('показанное имя и пустое поле — не правка: имя остаётся по умолчанию и следует за FK-таблицей', () => {
    const a = column('user_id', 'fk', fk)
    expect(columnNameEdit(a, 'user_id')).toBe(false)
    expect(columnNameEdit(a, '')).toBe(false)
    expect(columnNameEdit(a, 'owner_id')).toBe(true)
    expect(columnNameEdit(column('owner', 'fk', { ...fk, default_name: false }), '')).toBe(true)
  })
})

describe('колонки времени: created_at, updated_at, deleted_at', () => {
  it('тип datetime; created_at — NOT NULL с Default now(), updated_at и deleted_at — NULL с Default NULL', () => {
    const bodies = timestampColumns.map((c) => timestampColumnBody('ent', 'id', c))
    expect(bodies.map((b) => [b.name_db, b.type, b.nullable, b.default])).toEqual([
      ['created_at', 'datetime', false, 'now()'],
      ['updated_at', 'datetime', true, 'NULL'],
      ['deleted_at', 'datetime', true, 'NULL'],
    ])
    expect(bodies[0]).toMatchObject({ entity_id: 'ent', primary_key: false, unique: false, fk_table: '' })
  })

  it('hasColumn — колонка с таким именем уже есть', () => {
    const attrs = [column('created_at', 'datetime')]
    expect(hasColumn(attrs, 'created_at')).toBe(true)
    expect(hasColumn(attrs, 'updated_at')).toBe(false)
  })
})
