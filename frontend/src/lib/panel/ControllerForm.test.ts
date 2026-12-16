import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeController, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import ControllerForm from './ControllerForm.svelte'

const ROW_RE = (heading: string, label: string) =>
  new RegExp(`<div class="section-header[^"]*">(?:(?!</div>)[\\s\\S])*?<h2>${heading}(?:<!--[^>]*-->)*</h2>(?:(?!</div>)[\\s\\S])*?aria-label="${label}"`)

function controllerNode(endpoints: TreeController['endpoints'] = [], path = '/api/item', template = 'maker') {
  const ctl: TreeController = { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path, endpoints }
  const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'svc', template, has_entities: false, has_api: true, requests: [], responses: [],
    fixed: true, entities: [], controllers: [ctl],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ctl')
  if (!node) throw new Error('нет узла контроллера')
  return node
}

const ep = (id: string, name: string, method: string) =>
  ({ source_id: null, timeout_ms: null, retries: null, id, saved_name: '', name, method, path: '/' + name, full_path: '', draft: false, errors: [], request_id: null, response_id: null })

describe('ControllerForm: страница контроллера (№14, 15.2)', () => {
  it('блока DTO нет: только имя, путь и таблица endpoint', () => {
    const html = render(ControllerForm, { props: { node: controllerNode([ep('e1', 'list', 'GET')]) } }).body
    expect(html).not.toContain('Dtos')
    expect(html.match(/<table/g)?.length).toBe(1)
  })

  it('у контроллера go такой же состав', () => {
    const html = render(ControllerForm, { props: { node: controllerNode([], '/api/item', 'go') } }).body
    expect(html).not.toContain('Dtos')
  })

  it('заголовок «Endpoints», «+ Endpoint» после строк endpoint', () => {
    const html = render(ControllerForm, { props: { node: controllerNode([ep('ep', 'list', 'GET')]) } }).body
    expect(html).toMatch(/<h3>Endpoints(?:<!--[^>]*-->)*<\/h3>/)
    expect(listAddAt(html, 'Add endpoint', 'Endpoint')).toBeGreaterThan(html.indexOf('value="list"'))
  })

  it('имя контроллера в заголовке, корзина «Удалить контроллер» в той же строке (TASK 2, FAQ 4, 20)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode() } }).body
    expect(html).toMatch(ROW_RE('item', 'Delete controller'))
    expect(html).not.toMatch(/>Delete controller</)
  })
})

describe('ControllerForm: строки endpoint — те же, что на странице endpoint (FAQ 17)', () => {
  it('строка: name, method, префикс и path, затем Request, Response, переход и корзина', () => {
    const node = controllerNode([ep('e1', 'list', 'GET'), ep('e2', 'create', 'POST')])
    const html = render(ControllerForm, { props: { node } }).body
    expect(html).toMatch(/<th[^>]*>Name<\/th>\s*<th[^>]*>Method<\/th>\s*<th[^>]*>Path<\/th>\s*<th[^>]*>Request<\/th>\s*<th[^>]*>Response<\/th>/)
    expect(html).toMatch(/value="list"[\s\S]*?<option value="GET"[^>]*selected[\s\S]*?value="\/api\/item"[\s\S]*?aria-label="Request"[\s\S]*?aria-label="Response"[\s\S]*?aria-label="Go to endpoint"[\s\S]*?aria-label="Delete endpoint"/)
    expect(html).toMatch(/value="create"[\s\S]*?<option value="POST"[^>]*selected/)
  })
})

describe('ControllerForm: ошибки полей из дерева (шаг 7б)', () => {
  it('ошибка path из дерева показывает «не заполнено» под полем', () => {
    const node = controllerNode([], '')
    node.errors = [{ confirm: false, name: 'path', message: 'required' }]
    const html = render(ControllerForm, { props: { node } }).body
    expect(html).toContain('not filled')
  })
})
