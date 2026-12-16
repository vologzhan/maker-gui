import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeClient, TreeEndpoint, TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import EndpointForm from './EndpointForm.svelte'
import ManualClientPanel from './ManualClientPanel.svelte'
import { treeStore } from '../state.svelte'

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

const method: TreeEndpoint = { id: 'mm', name: 'Create', saved_name: 'Create', method: 'POST', path: '/breeds', full_path: '/breeds', draft: false, request_id: 'mq-d', response_id: null, errors: [], source_id: null, timeout_ms: null, retries: null }
const manual: TreeClient = { id: 'mc', name: 'breed', saved_name: 'breed', source: '', source_id: null, url: 'http://breed', timeout_ms: 10000, retries: 2,
  endpoints: [method],
  requests: [{ id: 'mq', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [{ id: 'mq-d', name: 'BreedCreate', saved_name: 'BreedCreate', fields: [], draft: false, errors: [], source_id: null }] }],
  responses: [{ id: 'mr', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [] }], stale: [], draft: false, errors: [] }

function manualNode(): TreeNode {
  const svc: TreeService = { clients: [manual], has_clients: true, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'blog', name: 'blog', template: 'go', has_entities: false, has_api: true, fixed: false, entities: [], controllers: [], requests: [], responses: [] }
  const data: TreeGet = { templates: [], services: [svc], field_types: [], column_types: [] }
  const roots = buildTree(data)
  treeStore.roots = roots
  const node = flatten(roots).find((n) => n.kind === 'client')
  if (!node) throw new Error('нет узла клиента')
  return node
}

describe('страница ручного клиента (№15, 31)', () => {
  it('методы в таблице, Requests и Responses с Dto клиента; источника нет', () => {
    const html = strip(render(ManualClientPanel, { props: { node: manualNode() } }).body)
    expect(html).toContain('Create')
    expect(html).toContain('POST')
    expect(html).toContain('Requests')
    expect(html).toContain('BreedCreate')
    expect(html).toContain('Responses')
    expect(html).not.toContain('Source:')
  })

  it('метод ручного клиента: префикса пути нет ни в таблице, ни на странице метода', () => {
    const html = strip(render(ManualClientPanel, { props: { node: manualNode() } }).body)
    expect(html).not.toContain('Group path')
    const form = flatten(buildTree({ templates: [], services: [{ clients: [manual], has_clients: true, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'blog', name: 'blog', template: 'go', has_entities: false, has_api: true, fixed: false, entities: [], controllers: [], requests: [], responses: [] }], field_types: [], column_types: [] }))
      .find((n) => n.kind === 'endpoint')
    if (!form) throw new Error('нет метода')
    expect(strip(render(EndpointForm, { props: { node: form } }).body)).not.toContain('Group path')
  })

  it('метод клиента: таймаут и повторы с значением клиента; подсказка для POST', () => {
    const method = flatten(buildTree({ templates: [], services: [{ clients: [manual], has_clients: true, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'blog', name: 'blog', template: 'go', has_entities: false, has_api: true, fixed: false, entities: [], controllers: [], requests: [], responses: [] }], field_types: [], column_types: [] }))
      .find((n) => n.kind === 'endpoint')
    if (!method) throw new Error('нет метода')
    const html = strip(render(EndpointForm, { props: { node: method } }).body)
    expect(html).toContain('placeholder="10000"')
    expect(html).toContain('placeholder="2"')
    expect(html).toContain('Shared retries do not apply to POST and PATCH.')
  })
})
