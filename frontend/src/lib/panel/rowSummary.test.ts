import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeAttribute, TreeController, TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import { openRows } from './openRows.svelte'
import { rowSummary } from './rowSummary'
import SectionPanel from './SectionPanel.svelte'

const column = (id: string, over: Partial<TreeAttribute> = {}): TreeAttribute => ({ ek_service: '', ek_table: '', ek_column: '', ek_type: '', 
  id, saved_name: '', saved_type: '', name_db: id, type: 'int', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
  nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [], ...over,
})
const fk = (id: string, table: string, link = false) => column(id, { type: 'fk', fk_table: table, link })
const table = (id: string, attributes: TreeAttribute[], over: Partial<TreeEntity> = {}): TreeEntity => ({
  id, name: id, saved_name: '', attributes, m2m: false, link_columns: [], link_tables: [], relations: [], draft: false, errors: [], ...over,
})
const ctl: TreeController = {
  id: 'item', name: 'item', saved_name: '', path: '/api/item', draft: false, errors: [],
  endpoints: [{ retries: null, source_id: null, timeout_ms: null, id: 'list', saved_name: '', name: 'list', method: 'get', path: '', full_path: '', draft: false, errors: [], request_id: null, response_id: null }],
}

function nodes(entities: TreeEntity[]): TreeNode[] {
  const svc: TreeService = { clients: [], has_clients: false, id: 'shop', name: 'shop', saved_name: '', template: 'go', has_entities: true, has_api: true, requests: [], responses: [],
    fixed: false, entities, controllers: [ctl], migration: null, has_migrations: false, has_docker: false, draft: false, errors: [] }
  return flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] }))
}

const find = (entities: TreeEntity[], kind: string) => nodes(entities).find((n) => n.kind === kind)!

describe('rowSummary: сводка свёрнутой строки', () => {
  it('таблица — число колонок и пометка m2m, без связей', () => {
    expect(rowSummary(find([table('order', [column('id'), fk('user_id', 'user')])], 'entity'))).toEqual({ mark: '', details: null, count: '2 columns' })
    const link = table('link', [fk('user_id', 'user', true), fk('tag_id', 'tag', true)], { m2m: true })
    expect(rowSummary(find([link], 'entity'))).toEqual({ mark: 'm2m', details: null, count: '2 columns' })
  })

  it('контроллер — путь и endpoint, сервис — шаблон и размеры разделов', () => {
    expect(rowSummary(find([], 'controller'))).toEqual({ mark: '', details: '/api/item', count: '1 endpoint' })
    expect(rowSummary(find([table('a', []), table('b', [])], 'service'))).toEqual({ mark: 'go', details: null, count: '1 controller, 2 tables' })
  })
})

describe('строки списков свёрнуты по умолчанию', () => {
  const page = (entities: TreeEntity[], kind: string) => render(SectionPanel, { props: { node: find(entities, kind) } }).body

  it.each(['services', 'controllers', 'entities'])('%s — сводка без полей ввода', (kind) => {
    const html = page([table('plain', [column('id')])], kind)
    expect(html).toContain('aria-expanded="false"')
    expect(html).toContain('summary-name')
    expect(html).not.toContain('<input')
  })

  it('таблица с ошибкой и черновик раскрыты', () => {
    expect(page([table('broken', [column('id', { errors: [{ confirm: false, name: 'type', message: 'x' }] })])], 'entities')).toContain('aria-expanded="true"')
    expect(page([table('fresh', [], { draft: true })], 'entities')).toContain('aria-expanded="true"')
  })

  it('выбор пользователя сохраняется между открытиями страницы', () => {
    const entity = table('kept', [])
    openRows.set(find([entity], 'entity'), true)
    expect(page([entity], 'entities')).toContain('aria-expanded="true"')
  })
})
