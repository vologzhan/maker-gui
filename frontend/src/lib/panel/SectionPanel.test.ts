import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import SectionPanel from './SectionPanel.svelte'

function entitiesSection(): TreeNode {
  const ent: TreeEntity = { id: 'ent', name: 'product', attributes: [], m2m: false, relations: [] }
  const svc: TreeService = { has_migrations: true, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
    has_fields: false, fixed: false, entities: [ent], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'entities')
  if (!section) throw new Error('нет раздела таблиц')
  return section
}

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function controllersSection(): TreeNode {
  const svc: TreeService = { has_migrations: false, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
    has_fields: false, fixed: false, entities: [], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
  if (!section) throw new Error('нет раздела контроллеров')
  return section
}

describe('SectionPanel: группы с endpoint (TASK 17, 18, 21, 22, FAQ 9)', () => {
  it('у каждой группы путь, строка endpoint — ячейки имя, метод, путь (FAQ 7); под endpoint контроллера — «+ Endpoint»', () => {
    const ep = { id: 'ep', name: 'list', method: 'post', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }
    const svc: TreeService = { has_migrations: false, migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
      has_fields: false, fixed: false, entities: [],
      controllers: [{ id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [ep] }],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = render(SectionPanel, { props: { node: section } }).body
    expect(html).toContain('/api/item')
    expect(strip(html)).toMatch(/<span class="cell[^"]*"(?: style="[^"]*")?>POST<\/span>\s*<span class="cell[^"]*">\/api\/item\/list<\/span>/)
    const plus = listAddAt(html, 'Add endpoint', 'Endpoint')
    expect(plus).toBeGreaterThan(html.indexOf('/api/item/list'))
    expect(html.indexOf('aria-label="Delete controller"')).toBeGreaterThan(-1)
  })
})

describe('SectionPanel: заголовок раздела групп контроллеров (TASK 20, FAQ 5, 11)', () => {
  it('заголовок — «Контроллеры», «+ Контроллер» под списком', () => {
    const html = render(SectionPanel, { props: { node: controllersSection() } }).body
    expect(html).toMatch(/<h2>Controllers(?:<!--[^>]*-->)*<\/h2>/)
    expect(listAddAt(html, 'Add controller', 'Controller')).toBeGreaterThan(html.indexOf('Nothing yet.'))
  })
})

describe('SectionPanel: список детей, плюсы под списком и удаление в строке (FAQ 5, 11)', () => {
  it('показывает таблицы, корзину в строке, «+ Таблица» и «+ Таблица m2m» под списком', () => {
    const html = render(SectionPanel, { props: { node: entitiesSection() } }).body
    expect(html).toContain('value="product"')
    expect(html).toContain('aria-label="Delete table"')
    const end = html.lastIndexOf('Add column')
    expect(listAddAt(html, 'Add table', 'Table')).toBeGreaterThan(end)
    expect(html.slice(end)).toContain('>Many-to-many table<')
  })

  it('строка таблицы — сворачивание, поле имени со значком перехода к таблице и корзина', () => {
    const html = strip(render(SectionPanel, { props: { node: entitiesSection() } }).body)
    expect(html).toMatch(/<div class="entity-head[^"]*"[^>]*>\s*<button class="chevron[^"]*"[^>]*aria-label="Collapse"[\s\S]*?value="product"[\s\S]*?aria-label="Go to table"[\s\S]*?aria-label="Delete table"/)
  })
})

describe('SectionPanel: блок колонок под каждой таблицей', () => {
  it('под строкой таблицы — таблица колонок как на странице таблицы, без заголовка «Columns» и без «Relations», раскрыт по умолчанию', () => {
    const html = strip(render(SectionPanel, { props: { node: entitiesSection() } }).body)
    const row = html.indexOf('value="product"')
    expect(row).toBeGreaterThan(-1)
    expect(html.indexOf('>Name</th>')).toBeGreaterThan(row)
    expect(html).not.toContain('<h3>Columns</h3>')
    expect(html).not.toContain('<h3>Relations</h3>')
    expect(html).toContain('No columns yet.')
    expect(html).toContain('aria-label="Add column"')
  })
})

describe('SectionHeader: действия сразу за заголовком, без прижатия вправо (TASK 9, FAQ 5)', () => {
  it('блок действий идёт непосредственно после h2 в общем контейнере заголовка', () => {
    const html = strip(render(SectionPanel, { props: { node: controllersSection() } }).body)
    expect(html).toMatch(/<div class="section-header[^"]*"><h2>Controllers<\/h2>\s*<div class="actions[^"]*">/)
  })
})

describe('SectionPanel: одна сетка на странице «Контроллеры» (TASK 5, 6, 7, FAQ 9, 10, 11)', () => {
  const ep = (id: string, name: string, full_path: string) =>
    ({ id, name, method: 'get', path: '', full_path, draft: false, missing: [], request: [], response: [] })

  it('контроллеры и их endpoint — прямые строки одной сетки из 4 колонок; путь контроллера в ячейке пути', () => {
    const svc: TreeService = { has_migrations: false, migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
      has_fields: false, fixed: false, entities: [],
      controllers: [
        { id: 'c1', name: 'item', path: '/api/item', dtos: [], endpoints: [ep('e1', 'list', '/api/item/list')] },
        { id: 'c2', name: 'user', path: '/api/user', dtos: [], endpoints: [ep('e2', 'get', '/api/user/get')] },
      ],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = strip(render(SectionPanel, { props: { node: section } }).body)
    expect(html.match(/class="row-grid/g)?.length).toBe(1)
    expect(html).toMatch(/style="grid-template-columns: repeat\(4, max-content\);?"/)
    const grid = html.slice(html.indexOf('class="row-grid'))
    const body = grid.slice(grid.indexOf('>') + 1, grid.lastIndexOf('</ul>'))
    expect(body).not.toMatch(/<ul/)
    const names = [...body.matchAll(/<li class="list-row[^"]*">\s*<a class="link cell[^"]*"[^>]*>([^<]*)<\/a>/g)].map((m) => m[1])
    expect(names).toEqual(['item', 'list', 'user', 'get'])
    expect(body).toContain('<a class="link cell name')
    expect(body).toMatch(/href="#shop\/[^"]*\/item\/list"[^>]*>list<\/a>/)
    expect(body).toMatch(/>item<\/a>\s*<span class="cell[^"]*"><\/span>\s*<span class="cell path[^"]*">\/api\/item<\/span>\s*<div class="cell actions/)
  })
})

describe('SectionPanel: подписи «Сервис <имя>» над заголовком нет (FAQ 20)', () => {
  it('на странице раздела нет текста «Сервис shop»', () => {
    expect(strip(render(SectionPanel, { props: { node: entitiesSection() } }).body)).not.toContain('Service shop')
    expect(strip(render(SectionPanel, { props: { node: controllersSection() } }).body)).not.toContain('Service shop')
  })
})
