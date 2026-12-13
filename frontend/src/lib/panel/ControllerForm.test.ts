import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeController, TreeField, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import ControllerForm from './ControllerForm.svelte'

const ROW_RE = (heading: string, label: string) =>
  new RegExp(`<div class="section-header[^"]*">(?:(?!</div>)[\\s\\S])*?<h2>${heading}(?:<!--[^>]*-->)*</h2>(?:(?!</div>)[\\s\\S])*?aria-label="${label}"`)

const f = (id: string, name: string): TreeField => ({ id, saved_name: '', name, type: 'string', array: false, optional: false, source: '', draft: false, errors: [], })

function controllerNode(has_fields: boolean, template = 'maker', endpoints: TreeController['endpoints'] = []) {
  const ctl: TreeController = { draft: false, errors: [], 
    id: 'ctl', saved_name: '', name: 'item', path: '/api/item',
    endpoints,
    dtos: [{ draft: false, errors: [], id: 'dto', saved_name: '', name: 'ItemDto', fields: [f('a', 'title'), f('b', 'count')] }],
  }
  const svc: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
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
    expect(html).toContain('Dto types')
    expect(html).toContain('ItemDto')
    expect(html.match(/<table/g)?.length).toBe(2)
    expect(html).not.toContain('Source')
  })

  it('у контроллера go раздела нет (FAQ 13)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(false, 'go') } }).body
    expect(html).not.toContain('Dto types')
  })
})

describe('ControllerForm: endpoint и удаление (FAQ 11)', () => {
  const ep = { id: 'ep', saved_name: '', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, errors: [], request: [], response: [] }

  it('список endpoint, «+ Endpoint» нет и «Удалить контроллер»', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true, 'maker', [ep]) } }).body
    expect(html).toContain('list')
    expect(html).toContain('Delete controller')
    expect(html).not.toContain('+ Endpoint')
  })

  it('подписи вида над заголовком нет, имя в заголовке, корзина в той же строке справа (TASK 2, 13, 14, FAQ 4, 20)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).not.toMatch(/>(?:<!--[^>]*-->)*Controller(?:<!--[^>]*-->)*</)
    expect(html).toMatch(ROW_RE('item', 'Delete controller'))
    expect(html).not.toMatch(/>Delete controller</)
  })
})

describe('ControllerForm: «+ Тип DTO» внизу списка типов', () => {
  it('плюс «Тип DTO» после всех типов', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(listAddAt(html, 'Add dto type', 'Dto type')).toBeGreaterThan(html.lastIndexOf('</table>'))
  })
})

describe('DtoBlock: корзина в строке имени типа, «+ Поле» под полями (решение 5, FAQ 8)', () => {
  it('корзина «Удалить тип» в строке имени, «+ Поле» после таблицы полей', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).toMatch(/<div class="head[^"]*">\s*<div class="control-row[^"]*">[\s\S]*?aria-label="Name"[\s\S]*?aria-label="Delete dto type"/)
    const plus = listAddAt(html, 'Add field', 'Field')
    expect(plus).toBeGreaterThan(html.indexOf('</table>'))
  })
})

describe('ControllerForm: раздел «Endpoints» с «+ Endpoint» под списком', () => {
  const ep = { id: 'ep', saved_name: '', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, errors: [], request: [], response: [] }

  it('заголовок «Endpoints», «+ Endpoint» после строк endpoint', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true, 'maker', [ep]) } }).body
    expect(html).toMatch(/<h3>Endpoints(?:<!--[^>]*-->)*<\/h3>/)
    expect(listAddAt(html, 'Add endpoint', 'Endpoint')).toBeGreaterThan(html.indexOf('value="list"'))
  })
})

describe('ControllerForm: endpoint — та же таблица, что на странице Controllers', () => {
  const ep = (id: string, name: string, method: string) =>
    ({ id, saved_name: '', name, method, path: '/' + name, full_path: '', draft: false, errors: [], request: [], response: [] })

  it('строки таблицы: name, method, префикс контроллера и path, затем переход и корзина', () => {
    const node = controllerNode(true, 'maker', [ep('e1', 'list', 'Get'), ep('e2', 'create', 'Post')])
    const html = render(ControllerForm, { props: { node } }).body
    expect(html).toMatch(/<th[^>]*>Name<\/th>\s*<th[^>]*>Method<\/th>\s*<th[^>]*>Path<\/th>/)
    expect(html).toMatch(/value="list"[\s\S]*?<option value="GET"[^>]*selected[\s\S]*?value="\/api\/item"[\s\S]*?value="\/list"[\s\S]*?aria-label="Go to endpoint"[\s\S]*?aria-label="Delete endpoint"/)
    expect(html).toMatch(/value="create"[\s\S]*?<option value="POST"[^>]*selected/)
  })
})

describe('ControllerForm: ошибки полей из дерева (шаг 7б)', () => {
  it('ошибка path из дерева показывает «не заполнено» под полем', () => {
    const node = controllerNode(true)
    node.data = { ...(node.data as TreeController), path: '' }
    node.errors = [{ name: 'path', message: 'required' }]
    const html = render(ControllerForm, { props: { node } }).body
    expect(html).toContain('not filled')
  })
})
