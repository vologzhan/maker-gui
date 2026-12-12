import { beforeEach, describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeEntity } from '../../api/response/tree'
import { m2mRowState, pickLinkColumn, toggleM2m } from './m2mRow'

function attr(name: string, extra: Partial<TreeAttribute> = {}): TreeAttribute {
  return { id: name, name_db: name, type: 'int', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
    ...extra,
  }
}

function fk(name: string, table: string, extra: Partial<TreeAttribute> = {}): TreeAttribute {
  return attr(name, { type: 'fk', fk_table: table, fk_column: 'id', ...extra })
}

function link(name: string, table: string): TreeAttribute {
  return fk(name, table, { link: true })
}

function entity(attributes: TreeAttribute[], m2m = true): TreeEntity {
  return { draft: false, errors: [], id: 'link', name: 'post_tag', attributes, m2m, relations: [] }
}

beforeEach(() => {
  toggleM2m(entity([], true), false)
})

describe('m2mRow', () => {
  it('выбор первого select: варианты второго без выбранной, второй пуст и «не заполнено», выбор второго даёт пару', () => {
    const a = fk('a', 'x')
    const b = fk('b', 'y')
    const c = fk('c', 'z')
    const tbl = entity([attr('id', { pk_row: true, primary_key: true }), a, b, c], true)

    expect(pickLinkColumn(tbl, 0, 'a')).toBeNull()
    const state = m2mRowState(tbl)
    expect(state.selects[0].value).toBe('a')
    expect(state.selects[1].options.map((o) => o.id)).toEqual(['b', 'c'])
    expect(state.selects[1].value).toBeNull()
    expect(state.selects[1].empty).toBe(true)

    expect(pickLinkColumn(tbl, 1, 'c')).toEqual({ id: 'link', name: 'post_tag', m2m: true, link_columns: ['a', 'c'] })
    const unnamed = { ...entity([fk('a', 'x'), fk('b', 'y'), fk('c', 'z')], true), name: '' }
    pickLinkColumn(unnamed, 0, 'a')
    expect(pickLinkColumn(unnamed, 1, 'c')?.name).toBe('x_z')
  })

  it('наполовину разорванная связка: целая колонка видна в первом списке, второй пуст', () => {
    const state = m2mRowState(entity([link('a', 'post'), fk('c', 'user')], true))
    expect(state.selects.map((s) => s.value)).toEqual(['a', null])
    expect(state.selects[1].empty).toBe(true)
  })

  it('смена пары: имя по умолчанию следует за таблицами, ручное имя сохраняется', () => {
    const named = (name: string) => ({ ...entity([link('a', 'post'), link('b', 'tag'), fk('c', 'user')], true), name })
    expect(pickLinkColumn(named('post_tag'), 1, 'c')?.name).toBe('post_user')
    expect(pickLinkColumn(named('custom'), 1, 'c')?.name).toBe('custom')
  })

  it('снять и включить при трёх FK — оба select пусты', () => {
    const tbl = entity([fk('a', 'x'), fk('b', 'y'), fk('c', 'z')], true)
    pickLinkColumn(tbl, 0, 'a')

    toggleM2m(tbl, false)
    toggleM2m(entity([fk('a', 'x'), fk('b', 'y'), fk('c', 'z')], false), true)

    const state = m2mRowState(entity([fk('a', 'x'), fk('b', 'y'), fk('c', 'z')], true))
    expect(state.selects.map((s) => s.value)).toEqual([null, null])
    expect(state.selects.map((s) => s.empty)).toEqual([true, true])
  })

  it('пара из дерева (link) — оба select заполнены, неполный выбор сбрасывается', () => {
    const pair = entity([link('a', 'x'), link('b', 'y'), fk('c', 'z')], true)
    pickLinkColumn(entity([fk('a', 'x'), fk('b', 'y'), fk('c', 'z')], true), 0, 'c')

    const state = m2mRowState(pair)
    expect(state.selects.map((s) => s.value)).toEqual(['a', 'b'])
    expect(state.selects.map((s) => s.empty)).toEqual([false, false])
    expect(state.selects[0].fkTable).toBe('x')
  })

  it('PK выключен — чекбокс неактивен с подсказкой; без связки — активен', () => {
    const off = m2mRowState(entity([attr('id', { pk_row: true, primary_key: false }), fk('a', 'x'), fk('b', 'y')], true))
    expect(off.disabled).toBe(true)
    expect(off.hint).toBe('Enable PK first')

    const on = m2mRowState(entity([attr('id', { pk_row: true, primary_key: true }), fk('a', 'x'), fk('b', 'y')], true))
    expect(on.disabled).toBe(false)
    expect(on.hint).toBe('')
  })

  it('без выбранной колонки кнопка «перейти» неактивна (fkTable пусто)', () => {
    const state = m2mRowState(entity([fk('a', 'x'), fk('b', 'y')], true))
    expect(state.selects.map((s) => s.fkTable)).toEqual(['', ''])
  })
})
