import { beforeEach, describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeEntity } from '../../api/response/tree'
import { m2mRowState, pickLink, toggleM2m } from './m2mRow'

function attr(name: string, extra: Partial<TreeAttribute> = {}): TreeAttribute {
  return { ek_service: '', ek_table: '', ek_column: '', ek_type: '', id: name, saved_name: '', saved_type: '', name_db: name, type: 'int', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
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
  return { draft: false, errors: [], id: 'link', saved_name: '', name: 'post_tag', attributes, m2m, link_columns: [], link_tables: [], relations: [] }
}

beforeEach(() => {
  toggleM2m(entity([], true), false)
})

const abc = () => [fk('a', 'x'), fk('b', 'y'), fk('c', 'z')]
const values = (state: ReturnType<typeof m2mRowState>) => state.selects.map((s) => s.value)
const labels = (state: ReturnType<typeof m2mRowState>, i: 0 | 1) => state.selects[i].groups.map((g) => [g.label, g.options.map((o) => o.label)])

describe('m2mRow', () => {
  it('ничего не подставляется: две FK-колонки без пары — оба select пусты', () => {
    const state = m2mRowState(entity([fk('a', 'x'), fk('b', 'y')]), ['x', 'y'])
    expect(values(state)).toEqual(['', ''])
    expect(state.selects.map((s) => s.empty)).toEqual([true, true])
    expect(state.selects.map((s) => s.fkTable)).toEqual(['', ''])
  })

  it('две секции: FK-колонки по имени и все таблицы; без FK-колонок — только таблицы', () => {
    expect(labels(m2mRowState(entity([attr('id'), fk('x_id', 'x'), fk('bad', '')]), ['x', 'y']), 0)).toEqual([
      ['Table columns', ['x_id']], ['All tables', ['x', 'y']],
    ])
    expect(labels(m2mRowState(entity([attr('id')]), ['x', 'y']), 1)).toEqual([['All tables', ['x', 'y']]])
  })

  it('FK-черновик без ошибок доступен, с ошибками — нет', () => {
    const columns = [fk('a', 'x', { draft: true }), fk('b', 'y', { draft: true, errors: [{ confirm: false, name: 'name_db', message: 'required' }] })]
    expect(labels(m2mRowState(entity(columns)), 0)).toEqual([['Table columns', ['a']]])
  })

  it('выбор первого select: во втором нет выбранной колонки, выбор второго даёт пару', () => {
    const tbl = entity(abc())
    expect(pickLink(tbl, 0, 'column:a')).toBeNull()
    const state = m2mRowState(tbl)
    expect(values(state)).toEqual(['column:a', ''])
    expect(labels(state, 1)).toEqual([['Table columns', ['b', 'c']]])
    expect(pickLink(tbl, 1, 'column:c')).toEqual({ id: 'link', name: 'post_tag', m2m: true, link_columns: ['a', 'c'], link_tables: [] })
  })

  it('таблицы: безымянная таблица получает имя по паре, одну таблицу можно выбрать дважды', () => {
    const unnamed = { ...entity([fk('a', 'x')]), name: '' }
    pickLink(unnamed, 0, 'column:a')
    expect(pickLink(unnamed, 1, 'table:y')).toEqual({ id: 'link', name: 'x_y', m2m: true, link_columns: ['a'], link_tables: ['y'] })
    pickLink(unnamed, 0, 'table:y')
    expect(m2mRowState(unnamed, ['y']).selects[0].fkTable).toBe('y')
    expect(pickLink(unnamed, 1, 'table:y')?.link_tables).toEqual(['y', 'y'])
  })

  it('пара черновика из дерева показана, удалённая колонка — пусто', () => {
    const draft = { ...entity([fk('a', 'x', { draft: true })]), link_columns: ['a'], link_tables: ['y'] }
    expect(values(m2mRowState(draft, ['y']))).toEqual(['column:a', 'table:y'])
    expect(values(m2mRowState({ ...draft, attributes: [] }, ['y']))).toEqual(['', 'table:y'])
  })

  it('наполовину разорванная связка: целая колонка видна в первом списке, второй пуст', () => {
    const state = m2mRowState(entity([link('a', 'post'), fk('c', 'user')]))
    expect(values(state)).toEqual(['column:a', ''])
    expect(state.selects[1].empty).toBe(true)
  })

  it('смена пары: имя по умолчанию следует за таблицами, ручное имя сохраняется', () => {
    const named = (name: string) => ({ ...entity([link('a', 'post'), link('b', 'tag'), fk('c', 'user')]), name })
    expect(pickLink(named('post_tag'), 1, 'column:c')?.name).toBe('post_user')
    expect(pickLink(named('post_tag'), 1, 'table:user')?.name).toBe('post_user')
    expect(pickLink(named('custom'), 1, 'column:c')?.name).toBe('custom')
  })

  it('снять и включить — неполный выбор сброшен', () => {
    pickLink(entity(abc()), 0, 'column:a')
    toggleM2m(entity(abc()), false)
    expect(values(m2mRowState(entity(abc())))).toEqual(['', ''])
  })

  it('пара из дерева (link) — оба select заполнены, неполный выбор сбрасывается', () => {
    pickLink(entity(abc()), 0, 'column:c')
    const state = m2mRowState(entity([link('a', 'x'), link('b', 'y'), fk('c', 'z')]))
    expect(values(state)).toEqual(['column:a', 'column:b'])
    expect(state.selects[0].fkTable).toBe('x')
  })
})
