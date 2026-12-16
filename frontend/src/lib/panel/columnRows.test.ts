import { describe, expect, it } from 'vitest'
import type { TreeAttribute } from '../../api/response/tree'
import { canRemove, hasColumn, timestampColumnBody, timestampColumns, columnRows, createColumnBody, fkTableOptions, rowTypeLabel, rowTypeOptions, typeLabel, typeLocked } from './columnRows'

function column(name: string, type: string, extra: Partial<TreeAttribute> = {}): TreeAttribute {
  return { ek_service: '', ek_table: '', ek_column: '', ek_type: '', id: name, saved_name: '', saved_type: '', name_db: name, type, length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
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

  it('колонка составного ключа без цели — без удаления, тип редактируется (№6)', () => {
    const [keyPart] = columnRows([column('post_id', 'int', { primary_key: true })])
    expect(keyPart.isPk).toBe(false)
    expect(canRemove(keyPart)).toBe(false)
    expect(typeLocked(keyPart)).toBe(false)
  })

  it('обычная колонка — удаляется, тип редактируется', () => {
    const [plain] = columnRows([column('title', 'string')])
    expect(canRemove(plain)).toBe(true)
    expect(typeLocked(plain)).toBe(false)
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

describe('EK-строка (FAQ 4, 13)', () => {
  it('тип ek — isEk, без длины; подпись EK без цели, EK int / EK uuid с целью', () => {
    const [ek] = columnRows([column('user_id', 'ek', { ek_service: 'user-service', ek_table: 'user', ek_column: 'id', ek_type: 'uuid' })])
    expect(ek.isEk).toBe(true)
    expect(ek.isRef).toBe(true)
    expect(ek.showLength).toBe(false)
    expect(rowTypeLabel(ek)('ek')).toBe('EK uuid')
    expect(rowTypeLabel(columnRows([column('user_id', 'ek')])[0])('ek')).toBe('EK')
    expect(typeLabel('ek')).toBe('EK')
  })
})
