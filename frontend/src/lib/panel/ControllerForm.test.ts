import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeController, TreeField, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import ControllerForm from './ControllerForm.svelte'

/** h2 и кнопка aria-label находятся внутри одного div строки заголовка (PageHeader). */
const ROW_RE = (heading: string, label: string) =>
  new RegExp(`<div class="section-header[^"]*">(?:(?!</div>)[\\s\\S])*?<h2>${heading}(?:<!--[^>]*-->)*</h2>(?:(?!</div>)[\\s\\S])*?aria-label="${label}"`)

const f = (id: string, name: string): TreeField => ({ default_name: false,
  id, name, type: 'string', array: false, optional: false, source: '', draft: false, missing: [], error: '',
})

function controllerNode(has_fields: boolean, template = 'maker', endpoints: TreeController['endpoints'] = []) {
  const ctl: TreeController = { 
    id: 'ctl', name: 'item', path: '/api/item',
    endpoints,
    dtos: [{ default_name: false, id: 'dto', name: 'ItemDto', fields: [f('a', 'title'), f('b', 'count')] }],
  }
  const svc: TreeService = { has_migrations: false, migration: null,
    id: 'svc', name: 'svc', template, has_entities: false, has_controllers: true,
    has_fields, fixed: true, entities: [], controllers: [ctl],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ctl')
  if (!node) throw new Error('нет узла контроллера')
  return node
}

describe('ControllerForm: типы DTO', () => {
  it('у контроллера maker есть раздел и блок типа с таблицей полей без источника', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).toContain('Типы DTO')
    expect(html).toContain('ItemDto')
    expect(html.match(/<table/g)?.length).toBe(1)
    expect(html).not.toContain('Источник')
  })

  it('у контроллера go раздела нет (FAQ 13)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(false, 'go') } }).body
    expect(html).not.toContain('Типы DTO')
  })
})

describe('ControllerForm: endpoint и удаление (FAQ 11)', () => {
  const ep = { id: 'ep', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }

  it('список endpoint, «+ Endpoint» нет и «Удалить контроллер»', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true, 'maker', [ep]) } }).body
    expect(html).toContain('list')
    expect(html).toContain('Удалить контроллер')
    expect(html).not.toContain('+ Endpoint')
  })

  it('подписи вида над заголовком нет, имя в заголовке, корзина в той же строке справа (TASK 2, 13, 14, FAQ 4, 20)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).not.toMatch(/>(?:<!--[^>]*-->)*Контроллер(?:<!--[^>]*-->)*</)
    expect(html).toMatch(ROW_RE('item', 'Удалить контроллер'))
    expect(html).not.toMatch(/>Удалить контроллер</)
  })
})

describe('ControllerForm: «+ Тип DTO» внизу списка типов', () => {
  it('плюс «Тип DTO» после всех типов', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(listAddAt(html, 'Добавить тип', 'Тип DTO')).toBeGreaterThan(html.lastIndexOf('</table>'))
  })
})

describe('DtoBlock: корзина в строке имени типа, «+ Поле» под полями (решение 5, FAQ 8)', () => {
  it('корзина «Удалить тип» в строке имени, «+ Поле» после таблицы полей', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).toMatch(/<div class="head field-row[^"]*">(?:(?!<\/div>)[\s\S])*?aria-label="Удалить тип"/)
    const plus = listAddAt(html, 'Добавить поле', 'Поле')
    expect(plus).toBeGreaterThan(html.indexOf('</table>'))
  })
})

describe('ControllerForm: раздел «Endpoints» с «+ Endpoint» под списком', () => {
  const ep = { id: 'ep', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }

  it('заголовок «Endpoints», «+ Endpoint» после строк endpoint', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true, 'maker', [ep]) } }).body
    expect(html).toMatch(/<h3>Endpoints(?:<!--[^>]*-->)*<\/h3>/)
    expect(listAddAt(html, 'Добавить endpoint', 'Endpoint')).toBeGreaterThan(html.indexOf('/api/item/list'))
  })
})

describe('ControllerForm: endpoint — строки общей сетки (TASK 8, 9, 10, FAQ 7, 8, 10)', () => {
  const ep = (id: string, name: string, method: string, full_path: string) =>
    ({ id, name, method, path: '', full_path, draft: false, missing: [], request: [], response: [] })
  const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')
  const ROW = (name: string, method: string, path: string) => new RegExp(
    `<li class="list-row[^"]*">\\s*<a class="link cell[^"]*"[^>]*>${name}</a>\\s*` +
    `<span class="cell[^"]*"(?: style="[^"]*")?>${method}</span>\\s*<span class="cell[^"]*">${path}</span>\\s*` +
    `<div class="cell actions[^"]*">(?:(?!</li>)[\\s\\S])*aria-label="Удалить endpoint"`)

  it('имя, метод и путь — отдельные ячейки, корзина в ячейке кнопок, без « · »; сетка из 4 колонок', () => {
    const node = controllerNode(true, 'maker', [ep('e1', 'list', 'Get', '/api/item/list'), ep('e2', 'create', 'Post', '/api/item')])
    const html = strip(render(ControllerForm, { props: { node } }).body)
    expect(html).toMatch(ROW('list', 'GET', '/api/item/list'))
    expect(html).toMatch(ROW('create', 'POST', '/api/item'))
    expect(html).not.toContain(' · ')
    expect(html).toMatch(/<ul class="row-grid[^"]*" style="grid-template-columns: repeat\(4, max-content\);?">/)
  })
})

describe('ControllerForm: обязательные имя и путь (№21)', () => {
  it('пустой путь показывает «не заполнено»', () => {
    const node = controllerNode(true)
    node.data = { ...(node.data as TreeController), path: '' }
    const html = render(ControllerForm, { props: { node } }).body
    expect(html).toContain('не заполнено')
  })
})
