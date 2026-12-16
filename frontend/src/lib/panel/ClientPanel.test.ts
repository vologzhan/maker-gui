import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeClient, TreeEndpoint, TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import ClientPanel from './ClientPanel.svelte'
import { treeStore } from '../state.svelte'

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function endpoint(id: string, method: string, path: string): TreeEndpoint {
  return { id, name: id, saved_name: id, method, path, full_path: path, draft: false, request_id: null, response_id: null, errors: [],
    source_id: null, timeout_ms: null, retries: null }
}

function clientNode(extra: Partial<TreeClient>): TreeNode {
  const client: TreeClient = { id: 'cl', name: 'shop', saved_name: 'shop', source: 'shop', source_id: 'src', url: 'http://x', timeout_ms: 10000, retries: 0,
    endpoints: [], requests: [], responses: [], stale: [], draft: false, errors: [], ...extra }
  const svc: TreeService = { clients: [client], has_clients: true, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'blog', name: 'blog', template: 'go', has_entities: false, has_api: true, fixed: false, entities: [], controllers: [], requests: [], responses: [] }
  const shop: TreeService = { ...svc, id: 'src', name: 'shop', clients: [], controllers: [{ id: 'user', name: 'user', saved_name: 'user', path: '', draft: false, errors: [],
    endpoints: [endpoint('create-src', 'POST', '/users'), endpoint('list-src', 'GET', '/users')] }] }
  const data: TreeGet = { templates: [], services: [svc, shop], field_types: [], column_types: [] }
  const roots = buildTree(data)
  treeStore.roots = roots
  const node = flatten(roots).find((n) => n.kind === 'client')
  if (!node) throw new Error('нет узла клиента')
  return node
}

describe('страница клиента к сервису (№15, 23, 25)', () => {
  it('источник написан, устаревший клиент — список разошедшегося и кнопка обновления', () => {
    const html = strip(render(ClientPanel, { props: { node: clientNode({ stale: [{ kind: 'endpoint', change: 'removed', text: 'user.Create' }] }) } }).body)
    expect(html).toContain('Source: shop')
    expect(html).toContain('user.Create')
    expect(html).toContain('Update client')
  })

  it('устаревание: строка содержит, что изменилось, и как', () => {
    const html = strip(render(ClientPanel, { props: { node: clientNode({ stale: [{ kind: 'field', change: 'removed', text: 'receipt / paid' }, { kind: 'dto', change: 'changed', text: 'card' }] }) } }).body)
    expect(html).toContain('Field receipt / paid: removed')
    expect(html).toContain('Dto card: changed')
  })

  it('источник не найден — сообщение и без кнопки обновления при отсутствии устаревания', () => {
    const html = strip(render(ClientPanel, { props: { node: clientNode({ source_id: null, stale: [] }) } }).body)
    expect(html).toContain('The source service was not found.')
    expect(html).not.toContain('Update client')
  })

  it('у отмеченного endpoint видны таймаут и повторы с подсказкой-значением клиента; у неотмеченного их нет', () => {
    const picked = clientNode({ endpoints: [{ ...endpoint('mine', 'POST', '/users'), source_id: 'create-src' }] })
    const html = strip(render(ClientPanel, { props: { node: picked } }).body)
    expect(html.match(/placeholder="[^"]*"/g)).toEqual(['placeholder="10000"', 'placeholder="0"'])
    expect(html.match(/Timeout, ms/g)).toHaveLength(4)
    expect(html).toContain('Shared retries do not apply to POST and PATCH.')
  })
})
