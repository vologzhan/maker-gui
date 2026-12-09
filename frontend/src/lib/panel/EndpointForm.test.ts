import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEndpoint, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import EndpointForm from './EndpointForm.svelte'

function endpointNode(service: Partial<TreeService>, ep: Partial<TreeEndpoint> = {}) {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [], controllers: [],
    ...service,
  }
  const endpoint: TreeEndpoint = { default_name: false,
    id: 'ep', name: 'list', method: 'Get', path: '', full_path: '/api/item', draft: false, missing: [],
    request: [], response: [], ...ep,
  }
  svc.controllers = [{ default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [endpoint] }]
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ep')
  if (!node) throw new Error('нет узла endpoint')
  return node
}

describe('EndpointForm', () => {
  it('строка маршрута: метод, серый префикс группы и путь endpoint по порядку (TASK 8, 9)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    const method = html.indexOf('<select')
    const prefix = html.indexOf('value="/api/item"')
    const path = html.indexOf('aria-label="Путь"')
    expect(method).toBeGreaterThan(-1)
    expect(prefix).toBeGreaterThan(method)
    expect(path).toBeGreaterThan(prefix)
    expect(html.slice(prefix - 200, prefix)).toContain('disabled')
  })

  it('кнопка «Удалить endpoint» сразу после заголовка (TASK 10, 11)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    expect(html).toMatch(/<h2>Endpoint<\/h2>(?:\s*<[^>]+>)*\s*Удалить endpoint/)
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
    const field = { default_name: false, id: 'f', name: 'items', type: '', array: true, optional: false, source: '', draft: false, missing: [], error: "field 'items': unknown type 'Controller'" }
    const html = render(EndpointForm, { props: { node: endpointNode({}, { response: [field] }) } }).body
    expect(html).toContain('unknown type')
    expect(html).toContain('role="alert"')
  })

  it('у сервиса go таблиц полей нет (FAQ 13)', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({ template: 'go', has_fields: false }) } }).body
    expect(html).not.toContain('<table')
  })
})
