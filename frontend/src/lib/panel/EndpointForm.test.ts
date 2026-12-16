import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeDtoFile, TreeEndpoint, TreeService } from '../../api/response/tree'
import { dtoChange, endpointUpdate } from './requests'
import { buildTree, flatten } from '../tree'
import EndpointForm from './EndpointForm.svelte'

const ROW_RE = (heading: string, label: string) =>
  new RegExp(`<div class="section-header[^"]*">(?:(?!</div>)[\\s\\S])*?<h2>${heading}(?:<!--[^>]*-->)*</h2>(?:(?!</div>)[\\s\\S])*?aria-label="${label}"`)

function endpointNode(service: Partial<TreeService>, ep: Partial<TreeEndpoint> = {}) {
  const svc: TreeService = { has_clients: false, clients: [], draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: false, has_api: true, requests: [], responses: [],
    fixed: true, entities: [], controllers: [],
    ...service,
  }
  const endpoint: TreeEndpoint = { retries: null, source_id: null, timeout_ms: null, 
    id: 'ep', saved_name: '', name: 'list', method: 'Get', path: '', full_path: '/api/item', draft: false, errors: [],
    request_id: null, response_id: null, ...ep,
  }
  svc.controllers = [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', endpoints: [endpoint] }]
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ep')
  if (!node) throw new Error('нет узла endpoint')
  return node
}

const withDtos: Partial<TreeService> = {
  requests: [{ id: 'f', saved_name: '', name: 'user', draft: false, errors: [], dtos: [{ source_id: null, id: 'rq', saved_name: '', name: 'UserCreate', fields: [], draft: false, errors: [] }] }] as TreeDtoFile[],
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

  it('страница endpoint без таблиц полей: поля живут в Dto', () => {
    const html = render(EndpointForm, { props: { node: endpointNode({}) } }).body
    expect(html).not.toContain('<table')
  })

  it('Request и Response — select с Dto раздела, ошибка выбора видна под полем', () => {
    const html = render(EndpointForm, { props: { node: endpointNode(withDtos, { request_id: 'rq' }) } }).body
    expect(html).toContain('aria-label="Request"')
    expect(html).toContain('aria-label="Response"')
    expect(html).toContain('UserCreate')
    const failed = render(EndpointForm, { props: { node: endpointNode(withDtos, { errors: [{ confirm: false, name: 'response_id', message: 'unknown dto' }] }) } }).body
    expect(failed).toContain('unknown dto')
    expect(failed).toContain('role="alert"')
  })

  it('без выбора переход недоступен с причиной', () => {
    const html = render(EndpointForm, { props: { node: endpointNode(withDtos) } }).body
    expect(html).toMatch(/<button[^>]*(?:disabled[^>]*aria-label="Dto not selected"|aria-label="Dto not selected"[^>]*disabled)/)
  })

  it('выбранный Dto — переход активен', () => {
    const html = render(EndpointForm, { props: { node: endpointNode(withDtos, { request_id: 'rq', response_id: 'rq' }) } }).body
    expect(html).toContain('aria-label="Go to Dto"')
    expect(html).not.toContain('Dto not selected')
  })

  it('выбор Response отправляет его id, остальные значения прежние', () => {
    const node = endpointNode(withDtos, { request_id: 'rq', path: '/x' })
    const d = node.data as TreeEndpoint
    expect(endpointUpdate(d, dtoChange('response', 'rq'))).toMatchObject({ id: 'ep', name: 'list', method: 'GET', path: '/x', request_id: 'rq', response_id: 'rq' })
    expect(endpointUpdate(d, dtoChange('request', ''))).toMatchObject({ name: 'list', path: '/x', request_id: undefined, response_id: undefined })
  })
})

