import { describe, expect, it } from 'vitest'
import type { TreeAttribute } from '../../api/response/tree'
import { columnRows, createColumnBody } from './columnRows'

function column(name: string, type: string): TreeAttribute {
  return { default_name: false,
    id: name, name_db: name, type, length: 0, error: '', default: '', fk_table: '', fk_type: '',
    nullable: false, primary_key: false, draft: false, missing: [],
  }
}

describe('columnRows', () => {
  it('длина показывается только у string (FAQ 10)', () => {
    const rows = columnRows([column('title', 'string'), column('count', 'int')])
    expect(rows.map((r) => r.showLength)).toEqual([true, false])
  })
})

describe('createColumnBody', () => {
  it('новая колонка — с переданным типом и пустым именем: имя подбирает бэкенд (FAQ 4, TASK 12)', () => {
    const body = createColumnBody('ent', 'new-id', 'int')
    expect(body).toMatchObject({ entity_id: 'ent', id: 'new-id', name_db: '', type: 'int', length: 0 })
  })
})
