import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeAttribute, TreeEntity } from '../../api/response/tree'
import M2mRow from './M2mRow.svelte'
import { m2mPkHint } from './m2mRow'

function attr(name: string, extra: Partial<TreeAttribute> = {}): TreeAttribute {
  return { default_name: false,
    id: name, name_db: name, type: 'int', length: 0, error: '', default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, missing: [],
    ...extra,
  }
}

function entity(attributes: TreeAttribute[], m2m: boolean): TreeEntity {
  return { id: 'ent', name: 'item', attributes, m2m, relations: [] }
}

const plain = entity([attr('id', { pk_row: true, primary_key: true }), attr('title')], false)
const linkPk = entity([
  attr('id', { pk_row: true, primary_key: false }),
  attr('author_id', { type: 'fk', fk_table: 'author', fk_column: 'id', link: true, primary_key: true }),
  attr('post_id', { type: 'fk', fk_table: 'post', fk_column: 'id', link: true, primary_key: true }),
], true)
const linkNoPk = entity([
  attr('id', { pk_row: true, primary_key: true }),
  attr('author_id', { type: 'fk', fk_table: 'author', fk_column: 'id', link: true }),
  attr('post_id', { type: 'fk', fk_table: 'post', fk_column: 'id', link: true }),
], true)

function html(data: TreeEntity) {
  return render(M2mRow, { props: { data, section: null } }).body.replace(/<!--[\s\S]*?-->/g, '')
}

describe('M2mRow', () => {
  it('обычная таблица: чекбокс без select, неактивен нет', () => {
    const out = html(plain)
    expect(out).toContain('many-to-many')
    expect(out).not.toContain('<select')
    expect(out).not.toMatch(/<input[^>]*type="checkbox"[^>]*disabled/)
    expect(out).not.toContain(m2mPkHint)
  })

  it('связка с парой: два select с колонками и «перейти» без выбранной FK-таблицы', () => {
    const out = html(linkNoPk)
    expect(out.match(/<select/g)).toHaveLength(2)
    expect(out).toMatch(/<input[^>]*type="checkbox"[^>]*checked/)
    expect(out).toContain('author_id')
  })

  it('связка с выключенным PK: чекбокс disabled и подсказка «Сначала включите PK»', () => {
    const out = html(linkPk)
    expect(out).toMatch(/<input[^>]*type="checkbox"[^>]*disabled/)
    expect(out).toContain(m2mPkHint)
  })
})
