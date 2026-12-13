import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEndpoint, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import EndpointForm from './EndpointForm.svelte'

const ROW_RE = (heading: string, label: string) =>
  new RegExp(`<div class="section-header[^"]*">(?:(?!</div>)[\\s\\S])*?<h2>${heading}(?:<!--[^>]*-->)*</h2>(?:(?!</div>)[\\s\\S])*?aria-label="${label}"`)

function endpointNode(service: Partial<TreeService>, ep: Partial<TreeEndpoint> = {}) {
  const svc: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: true, fixed: true, entities: [], controllers: [],
    ...service,
  }
  const endpoint: TreeEndpoint = { 
    id: 'ep', saved_name: '', name: 'list', method: 'Get', path: '', full_path: '/api/item', draft: false, errors: [],
    request: [], response: [], ...ep,
  }
  svc.controllers = [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', dtos: [], endpoints: [endpoint] }]
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ep')
  if (!node) throw new Error('нет узла endpoint')
  return node
}

describe('EndpointForm', () => {
  it('пустой путь endpoint не помечен «не заполнено» (FAQ 26)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}, { path: '' }) } }).body
    expect(html).not.toContain('not filled')
  })

  it('строка маршрута: метод, серый префикс группы и путь endpoint по порядку (TASK 8, 9)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    const method = html.indexOf('<select')
    const prefix = html.indexOf('value="/api/item"')
    const path = html.indexOf('aria-label="Path"')
    expect(method).toBeGreaterThan(-1)
    expect(prefix).toBeGreaterThan(method)
    expect(path).toBeGreaterThan(prefix)
    expect(html).toMatch(/<input[^>]*value="\/api\/item"[^>]*disabled/)
  })

  it('подпись «Путь» стоит над парой префикс + путь, до префикса; после префикса видимой подписи «Путь» нет', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    const prefix = html.indexOf('aria-label="Group path"')
    const title = html.indexOf('>Path<')
    expect(title).toBeGreaterThan(-1)
    expect(title).toBeLessThan(prefix)
    expect(html.indexOf('>Path<', prefix)).toBe(-1)
    expect(html).toContain('aria-label="Path"')
  })

  it('строка маршрута — общий компонент строки полей ControlRow (решение 8)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    expect(html).toMatch(/class="control-row large[^"]*"[\s\S]*aria-label="Method"[\s\S]*aria-label="Path"/)
  })

  it('подписи «Endpoint» нет, h2 с именем endpoint и корзина «Удалить endpoint» в одной строке (TASK 2, 10, 11, FAQ 4, 20)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    expect(html).not.toMatch(/>(?:<!--[^>]*-->)*Endpoint(?:<!--[^>]*-->)*</)
    expect(html).toMatch(ROW_RE('list', 'Delete endpoint'))
    expect(html).not.toMatch(/>Delete endpoint</)
  })

  it('у endpoint сервиса maker две таблицы полей: Request и Response', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    expect(html.match(/<table/g)?.length).toBe(2)
  })

  it('у черновика endpoint таблицы тоже есть (FAQ 8)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}, { draft: true }) } }).body
    expect(html.match(/<table/g)?.length).toBe(2)
  })

  it('поле с неизвестным типом в коде: ошибка видна в строке таблицы (бывший FieldForm.test)', () => {
    const field = { id: 'f', saved_name: '', name: 'items', type: '', array: true, optional: false, source: '', draft: false, errors: [{ name: 'type', message: "field 'items': unknown type 'Controller'" }] }
    const html = render(EndpointForm, { props: { node: endpointNode({}, { response: [field] }) } }).body
    expect(html).toContain('unknown type')
    expect(html).toContain('role="alert"')
  })

  it('у сервиса go таблиц полей нет (FAQ 13)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({ template: 'go', has_fields: false }) } }).body
    expect(html).not.toContain('<table')
  })
})

describe('EndpointForm: «+ Поле» внизу Request и Response', () => {
  it('плюс «Поле» под каждым списком полей, перед следующим разделом', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    const request = listAddAt(html, 'Add field', 'Field')
    const response = listAddAt(html.slice(request + 1), 'Add field', 'Field') + request + 1
    expect(request).toBeGreaterThan(html.indexOf('>Request<'))
    expect(request).toBeLessThan(html.indexOf('>Response<'))
    expect(response).toBeGreaterThan(html.indexOf('>Response<'))
  })
})
