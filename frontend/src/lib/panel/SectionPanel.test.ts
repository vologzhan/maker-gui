import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import SectionPanel from './SectionPanel.svelte'

function entitiesSection(): TreeNode {
  const ent: TreeEntity = { default_name: false, id: 'ent', name: 'product', attributes: [], m2m: false, relations: [] }
  const svc: TreeService = { default_name: false, has_migrations: true, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
    has_fields: false, fixed: false, entities: [ent], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'entities')
  if (!section) throw new Error('нет раздела таблиц')
  return section
}

/** SSR вставляет комментарии `<!---->` между узлами: для проверок разметки убираем их. */
const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function controllersSection(): TreeNode {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
    has_fields: false, fixed: false, entities: [], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
  if (!section) throw new Error('нет раздела контроллеров')
  return section
}

describe('SectionPanel: группы с endpoint (TASK 17, 18, 21, 22, FAQ 9)', () => {
  it('у каждой группы путь, строка endpoint — ячейки имя, метод, путь (FAQ 7); корзина контроллера стоит перед плюсом «Добавить endpoint» (FAQ 21)', () => {
    const ep = { default_name: false, id: 'ep', name: 'list', method: 'post', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }
    const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
      has_fields: false, fixed: false, entities: [],
      controllers: [{ default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [ep] }],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = render(SectionPanel, { props: { node: section } }).body
    expect(html).toContain('/api/item')
    expect(strip(html)).toMatch(/<span class="cell[^"]*">POST<\/span>\s*<span class="cell[^"]*">\/api\/item\/list<\/span>/)
    const plus = html.indexOf('aria-label="Добавить endpoint"')
    expect(plus).toBeGreaterThan(-1)
    expect(plus).toBeGreaterThan(html.indexOf('aria-label="Удалить контроллер"'))
    expect(html.indexOf('aria-label="Удалить контроллер"')).toBeGreaterThan(-1)
    expect(html).not.toContain('+ Endpoint')
  })
})

describe('SectionPanel: заголовок раздела групп контроллеров (TASK 20, FAQ 5, 11)', () => {
  it('заголовок — «Контроллеры», плюс «Добавить контроллер» в той же строке', () => {
    const html = render(SectionPanel, { props: { node: controllersSection() } }).body
    expect(html).toMatch(/<div class="section-header[^"]*">(?:(?!<\/div>)[\s\S])*?<h2>Контроллеры(?:<!--[^>]*-->)*<\/h2>(?:(?!<\/div>)[\s\S])*?aria-label="Добавить контроллер"/)
    expect(html).not.toContain('+ Добавить контроллер')
  })
})

describe('SectionPanel: список детей, плюс в заголовке и удаление в строке (FAQ 5, 11)', () => {
  it('показывает таблицы, плюс «Добавить таблицу» в заголовке раздела и корзину в строке', () => {
    const html = render(SectionPanel, { props: { node: entitiesSection() } }).body
    expect(html).toContain('product')
    expect(html).toMatch(/<div class="section-header[^"]*">(?:(?!<\/div>)[\s\S])*?aria-label="Добавить таблицу"/)
    expect(html).not.toContain('+ Добавить таблицу')
    expect(html).toContain('aria-label="Удалить таблицу"')
  })

  it('строка таблицы — ячейка имени и ячейка кнопок в сетке из 2 колонок (TASK 4, FAQ 9, 10)', () => {
    const html = strip(render(SectionPanel, { props: { node: entitiesSection() } }).body)
    expect(html).toMatch(/<ul class="row-grid[^"]*" style="grid-template-columns: repeat\(2, max-content\);?">\s*<li class="list-row[^"]*">\s*<a class="link cell[^"]*"[^>]*>product<\/a>\s*<div class="cell actions[^"]*">(?:(?!<\/li>)[\s\S])*aria-label="Удалить таблицу"/)
  })
})

describe('SectionHeader: действия сразу за заголовком, без прижатия вправо (TASK 9, FAQ 5)', () => {
  it('блок действий идёт непосредственно после h2 в общем контейнере заголовка', () => {
    const html = strip(render(SectionPanel, { props: { node: controllersSection() } }).body)
    expect(html).toMatch(/<div class="section-header[^"]*"><h2>Контроллеры<\/h2>\s*<div class="actions[^"]*">/)
  })
})

describe('SectionPanel: одна сетка на странице «Контроллеры» (TASK 5, 6, 7, FAQ 9, 10, 11)', () => {
  const ep = (id: string, name: string, full_path: string) =>
    ({ default_name: false, id, name, method: 'get', path: '', full_path, draft: false, missing: [], request: [], response: [] })

  it('контроллеры и их endpoint — прямые строки одной сетки из 4 колонок; путь контроллера в ячейке пути', () => {
    const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
      has_fields: false, fixed: false, entities: [],
      controllers: [
        { default_name: false, id: 'c1', name: 'item', path: '/api/item', dtos: [], endpoints: [ep('e1', 'list', '/api/item/list')] },
        { default_name: false, id: 'c2', name: 'user', path: '/api/user', dtos: [], endpoints: [ep('e2', 'get', '/api/user/get')] },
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
    expect(strip(render(SectionPanel, { props: { node: entitiesSection() } }).body)).not.toContain('Сервис shop')
    expect(strip(render(SectionPanel, { props: { node: controllersSection() } }).body)).not.toContain('Сервис shop')
  })
})
