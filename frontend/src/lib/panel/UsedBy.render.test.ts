import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeClient, TreeEndpoint, TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, endpointUsages, flatten, tableUsages, type TreeNode, type Usage } from '../tree'
import UsedBy from './UsedBy.svelte'

function service(id: string, name: string, extra: Partial<TreeService>): TreeService {
  return { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: name, migration: null,
    id, name, template: 'go', has_entities: true, has_api: true, fixed: false, entities: [], controllers: [], requests: [], responses: [], ...extra }
}

const endpoint: TreeEndpoint = { retries: null, source_id: null, timeout_ms: null, id: 'ep', saved_name: '', name: 'create', method: 'Post', path: '/x', full_path: '/api/x', draft: false, errors: [], request_id: null, response_id: null }
const client: TreeClient = { id: 'cl', name: 'catalog', saved_name: 'catalog', source: 'shop', source_id: 'shop-id', url: '', timeout_ms: 10000, retries: 0,
  endpoints: [{ ...endpoint, id: 'cep', source_id: 'ep' }], requests: [], responses: [], stale: [], draft: false, errors: [] }
const orderItem: TreeEntity = { draft: false, errors: [], id: 'order-item', saved_name: 'order_item', name: 'order_item', m2m: false, link_columns: [], link_tables: [], relations: [],
  attributes: [{ ek_service: 'shop', ek_table: 'product', ek_column: 'id', ek_type: 'int', type: 'ek', id: 'uid', saved_name: '', saved_type: '', name_db: 'user_id', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: true, errors: [] }] }
const product: TreeEntity = { draft: false, errors: [], id: 'product', saved_name: 'product', name: 'product', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }

const roots = buildTree({ templates: [], field_types: [], column_types: [], services: [
  service('shop-id', 'shop', { entities: [product], controllers: [{ id: 'ctl', name: 'api', saved_name: 'api', path: '/api', draft: false, errors: [], endpoints: [endpoint] }] }),
  service('order-id', 'order', { has_clients: true, entities: [orderItem], clients: [client] }),
] })

function find(kind: TreeNode['kind'], id: string): TreeNode {
  const node = flatten(roots).find((n) => n.kind === kind && n.id === id)
  if (!node) throw new Error(`нет узла ${kind} ${id}`)
  return node
}

function html(usages: Usage[]) {
  return render(UsedBy, { props: { usages } }).body.replace(/<!--[\s\S]*?-->/g, '')
}

describe('UsedBy: Used by страницы endpoint', () => {
  it('клиент другого сервиса — строка с переходом «Go to client»', () => {
    const out = html(endpointUsages(roots, 'ep'))
    expect(out).toContain('order / catalog')
    expect(out).toContain('aria-label="Go to client"')
  })

  it('endpoint, которого никто не выбрал, — «Not used»', () => {
    const out = html(endpointUsages(roots, 'none'))
    expect(out).toContain('Not used')
    expect(out).not.toContain('Go to client')
  })
})

describe('UsedBy: Used by страницы таблицы', () => {
  it('EK-колонка черновика — с меткой draft и переходом к таблице', () => {
    const out = html(tableUsages(roots, find('entity', 'product')))
    expect(out).toContain('order / order_item / user_id (draft)')
    expect(out).toContain('aria-label="Go to table"')
  })
})
