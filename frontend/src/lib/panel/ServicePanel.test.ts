import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import ServicePanel from './ServicePanel.svelte'

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

const ROW_RE = (heading: string, label: string) =>
  new RegExp(`<div class="section-header[^"]*">(?:(?!</div>)[\\s\\S])*?<h2>${heading}</h2>(?:(?!class="title)[\\s\\S])*?aria-label="${label}"`)

function serviceNode(fixed: boolean, over: Partial<TreeService> = {}): TreeNode {
  const svc: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: true, fixed, entities: [], controllers: [], ...over,
  }
  const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }
  const node = flatten(buildTree(data)).find((n) => n.kind === 'service')
  if (!node) throw new Error('нет узла сервиса')
  return node
}

describe('ServicePanel: кнопка удаления в строке заголовка (TASK 1.1, FAQ 4, 6, 8)', () => {
  it('нефиксированный сервис: имя и корзина «Удалить сервис» в одной строке заголовка', () => {
    const html = strip(render(ServicePanel, { props: { node: serviceNode(false) } }).body)
    expect(html).toMatch(ROW_RE('maker-gui', 'Delete service'))
    expect(html).not.toMatch(/>Delete service</)
  })

  it('фиксированный сервис: кнопки удаления нет', () => {
    const html = strip(render(ServicePanel, { props: { node: serviceNode(true) } }).body)
    expect(html).not.toContain('Delete service')
  })
})

describe('ServicePanel: шаблон в строке заголовка, разделы столбиком (TASK 6, 7, FAQ 5)', () => {
  it('select шаблона в той же строке, сразу после имени сервиса и перед корзиной', () => {
    const html = strip(render(ServicePanel, { props: { node: serviceNode(false) } }).body)
    expect(html).toMatch(/<div class="section-header[^"]*"><h2>maker-gui<\/h2>\s*<div class="template[^"]*">(?:(?!class="actions)[\s\S])*<select aria-label="Template"(?:(?!class="actions)[\s\S])*<div class="actions[^"]*">(?:(?!<\/div>)[\s\S])*?aria-label="Delete service"/)
    expect(html).not.toContain('<p class="template">')
  })

  it('каждый раздел — строка списка (ListRow, подсветка при наведении)', () => {
    const svc = { has_entities: true, controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', dtos: [], endpoints: [] }], entities: [{ draft: false, errors: [], id: 'e', saved_name: '', name: 'e', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }] }
    const html = strip(render(ServicePanel, { props: { node: serviceNode(false, svc) } }).body)
    expect(html).toMatch(/<li class="list-row[^"]*">(?:(?!<\/li>)[\s\S])*?>Controllers<\/a>(?:(?!<\/li>)[\s\S])*?· 1(?:(?!<\/li>)[\s\S])*?<\/li>\s*<li class="list-row[^"]*">(?:(?!<\/li>)[\s\S])*?>Tables<\/a>/)
  })
})

const section = (name: string, n: number) => new RegExp(`>${name}</a>\\s*<span class="cell[^"]*">· ${n}</span>`)

describe('ServicePanel: ссылки разделов со счётчиками (TASK 1.3, FAQ 9)', () => {
  const ctl = { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', dtos: [], endpoints: [] }
  const ent = (id: string) => ({ draft: false, errors: [], id, saved_name: '', name: id, attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] })

  it('одна группа и две таблицы: «Контроллеры · 1» и «Таблицы · 2» в одной строке', () => {
    const node = serviceNode(false, { has_entities: true, controllers: [ctl], entities: [ent('a'), ent('b')] })
    const html = strip(render(ServicePanel, { props: { node } }).body)
    expect(html).toMatch(section('Controllers', 1))
    expect(html).toMatch(section('Tables', 2))
    expect(html.indexOf('>Controllers<')).toBeLessThan(html.indexOf('>Tables<'))
  })

  it('без таблиц: ссылки «Таблицы» нет', () => {
    const html = strip(render(ServicePanel, { props: { node: serviceNode(false, { has_entities: false, controllers: [ctl] }) } }).body)
    expect(html).toMatch(section('Controllers', 1))
    expect(html).not.toContain('>Tables<')
  })

  it('порядок: заголовок, поле «Имя», ссылки разделов (TASK 11, 12)', () => {
    const node = serviceNode(false, { has_entities: true, controllers: [ctl], entities: [ent('a')] })
    const html = strip(render(ServicePanel, { props: { node } }).body)
    const at = (s: string) => html.indexOf(s)
    expect(at('<h2>maker-gui</h2>')).toBeGreaterThanOrEqual(0)
    expect(at('<h2>maker-gui</h2>')).toBeLessThan(at('aria-label="Template"'))
    expect(at('aria-label="Template"')).toBeLessThan(at('class="title'))
    expect(at('class="title')).toBeLessThan(at('>Controllers<'))
  })

  it('поле называется «Имя», текста «Имя сервиса» нет (TASK 11)', () => {
    const html = strip(render(ServicePanel, { props: { node: serviceNode(false) } }).body)
    expect(html).not.toContain('Service name')
    expect(html).toMatch(/<span class="title[^"]*">\s*Name\s*<\/span>/)
  })
})

describe('ServicePanel: информация о шаблоне и перечитывание убраны (FAQ 2, 7, 10)', () => {
  it('нет «Перечитать», флагов и пометки «фиксированный сервис»', () => {
    const html = strip(render(ServicePanel, { props: { node: serviceNode(true) } }).body)
    expect(html).not.toContain('Reload')
    expect(html).not.toContain('Code paths')
    expect(html).not.toContain('Shared types')
    expect(html).not.toContain('Template:')
    expect(html).not.toContain('фиксированный сервис')
  })
})

describe('ServicePanel: подписи «Сервис» над заголовком нет (FAQ 20)', () => {
  it('нет элемента с текстом «Сервис»', () => {
    expect(strip(render(ServicePanel, { props: { node: serviceNode(false) } }).body)).not.toMatch(/>\s*Service\s*</)
  })
})
