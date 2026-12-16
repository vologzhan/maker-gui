import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import SectionPanel from './SectionPanel.svelte'
import { openRows } from './openRows.svelte'

function opened(section: TreeNode): TreeNode {
  for (const child of section.children) openRows.set(child, true)
  return section
}

function entitiesSection(): TreeNode {
  const ent: TreeEntity = { draft: false, errors: [], id: 'ent', saved_name: '', name: 'product', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }
  const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: true, has_docker: false, saved_name: '', migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: true, has_api: false, requests: [], responses: [],
    fixed: false, entities: [ent], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'entities')
  if (!section) throw new Error('нет раздела таблиц')
  return section
}

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function controllersSection(): TreeNode {
  const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: false, has_api: true, requests: [], responses: [],
    fixed: false, entities: [], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
  if (!section) throw new Error('нет раздела контроллеров')
  return section
}

describe('SectionPanel: контроллеры с редактируемыми endpoint', () => {
  it('у контроллера поля name и path, справа значок перехода и корзина; endpoint — строки таблицы с name, method, префиксом и path, затем переход и корзина; под ними «+ Endpoint»', () => {
    const ep = { source_id: null, timeout_ms: null, retries: null, id: 'ep', saved_name: '', name: 'list', method: 'post', path: '/list', full_path: '/api/item/list', draft: false, errors: [], request_id: null, response_id: null }
    const svc: TreeService = { has_clients: false, clients: [], draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_api: true, requests: [], responses: [],
      fixed: false, entities: [],
      controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', endpoints: [ep] }],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = strip(render(SectionPanel, { props: { node: opened(section) } }).body)
    expect(html).toMatch(/<div class="collapse-head[^"]*"[^>]*>[\s\S]*?<button class="chevron[^"]*"[^>]*aria-label="Collapse"[\s\S]*?value="item"[\s\S]*?value="\/api\/item"[\s\S]*?aria-label="Go to controller"[\s\S]*?aria-label="Delete controller"/)
    const table = html.slice(html.indexOf('<table'), html.indexOf('</table>'))
    expect(table).toMatch(/<th[^>]*>Name<\/th>\s*<th[^>]*>Method<\/th>\s*<th[^>]*>Path<\/th>/)
    expect(table).toMatch(/<tr[^>]*>[\s\S]*value="list"[\s\S]*<option value="POST"[^>]*selected[\s\S]*value="\/api\/item"[\s\S]*value="\/list"[\s\S]*aria-label="Go to endpoint"[\s\S]*aria-label="Delete endpoint"/)
    expect(listAddAt(html, 'Add endpoint', 'Endpoint')).toBeGreaterThan(html.indexOf('</table>'))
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
  it('показывает таблицы, корзину в строке, «+ Таблица» под списком, без «+ Таблица m2m»; в строке — галочка many-to-many', () => {
    const html = render(SectionPanel, { props: { node: opened(entitiesSection()) } }).body
    expect(html).toContain('value="product"')
    expect(html).toContain('aria-label="Delete table"')
    const end = html.lastIndexOf('Add column')
    expect(listAddAt(html, 'Add table', 'Table')).toBeGreaterThan(end)
    expect(html).not.toContain('Table many-to-many')
    expect(html).toContain('>many-to-many<')
  })

  it('строка таблицы — сворачивание, поле имени со значком перехода к таблице и корзина', () => {
    const html = strip(render(SectionPanel, { props: { node: opened(entitiesSection()) } }).body)
    expect(html).toMatch(/<div class="collapse-head[^"]*"[^>]*>[\s\S]*?<button class="chevron[^"]*"[^>]*aria-label="Collapse"[\s\S]*?value="product"[\s\S]*?aria-label="Go to table"[\s\S]*?aria-label="Delete table"/)
  })
})

describe('SectionPanel: блок колонок под каждой таблицей', () => {
  it('под строкой таблицы — таблица колонок как на странице таблицы, без заголовка «Columns» и без «Relations»', () => {
    const html = strip(render(SectionPanel, { props: { node: opened(entitiesSection()) } }).body)
    const row = html.indexOf('value="product"')
    expect(row).toBeGreaterThan(-1)
    expect(html.indexOf('>Name</th>')).toBeGreaterThan(row)
    expect(html).not.toContain('<h3>Columns</h3>')
    expect(html).not.toContain('<h3>Relations</h3>')
    expect(html).toContain('No columns')
    expect(html).toContain('aria-label="Add column"')
  })
})

describe('SectionHeader: действия сразу за заголовком, без прижатия вправо (TASK 9, FAQ 5)', () => {
  it('блок действий идёт непосредственно после h2 в общем контейнере заголовка', () => {
    const html = strip(render(SectionPanel, { props: { node: controllersSection() } }).body)
    expect(html).toMatch(/<div class="section-header[^"]*"><h2>Controllers<\/h2>\s*<div class="actions[^"]*">/)
  })
})

describe('SectionPanel: блок на каждый контроллер', () => {
  it('у каждого контроллера свой сворачиваемый блок с таблицей своих endpoint', () => {
    const ep = (id: string, name: string) => ({ source_id: null, timeout_ms: null, retries: null, id, saved_name: '', name, method: 'get', path: '', full_path: '', draft: false, errors: [], request_id: null, response_id: null })
    const svc: TreeService = { has_clients: false, clients: [], draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_api: true, requests: [], responses: [],
      fixed: false, entities: [],
      controllers: [
        { draft: false, errors: [], id: 'c1', saved_name: '', name: 'item', path: '/api/item', endpoints: [ep('e1', 'list')] },
        { draft: false, errors: [], id: 'c2', saved_name: '', name: 'user', path: '/api/user', endpoints: [ep('e2', 'get')] },
      ],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = strip(render(SectionPanel, { props: { node: opened(section) } }).body)
    const blocks = html.split('<div class="collapse-block').slice(1)
    expect(blocks).toHaveLength(2)
    expect(blocks[0]).toContain('value="item"')
    expect(blocks[0]).toContain('value="list"')
    expect(blocks[0]).not.toContain('value="get"')
    expect(blocks[1]).toContain('value="user"')
    expect(blocks[1]).toContain('value="get"')
  })
})

describe('SectionPanel: подписи «Сервис <имя>» над заголовком нет (FAQ 20)', () => {
  it('на странице раздела нет текста «Сервис shop»', () => {
    expect(strip(render(SectionPanel, { props: { node: entitiesSection() } }).body)).not.toContain('Service shop')
    expect(strip(render(SectionPanel, { props: { node: controllersSection() } }).body)).not.toContain('Service shop')
  })
})

const homeService = (over: Partial<TreeService>): TreeService => ({ has_clients: false, clients: [], draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'x', name: 'x', template: 'go', has_entities: false, has_api: false, requests: [], responses: [], fixed: false,
  entities: [], controllers: [], ...over,
})

function servicesNode(services: TreeService[]): TreeNode {
  return buildTree({ templates: ['go'], field_types: [], column_types: [], services })[0]
}

const homeServices = () => [
  homeService({ id: 'a', name: 'shop', template: 'go', has_entities: true, has_api: true, requests: [], responses: [] }),
  homeService({ id: 'm', name: 'maker-gui', template: 'maker', fixed: true }),
]

const home = (services: TreeService[]) => strip(render(SectionPanel, { props: { node: opened(servicesNode(services)) } }).body)

describe('SectionPanel: список сервисов', () => {
  it('«+ Service» под списком', () => {
    const html = home(homeServices())
    expect(listAddAt(html, 'Add service', 'Service')).toBeGreaterThan(html.lastIndexOf('collapse-body'))
  })

  it('«Reload from disk» под заголовком, над списком; на других разделах её нет', () => {
    expect(home(homeServices())).toMatch(/<h2>Services<\/h2>[\s\S]*<div class="action-row[^"]*">(?:(?!<\/div>)[\s\S])*↻ Reload from disk[\s\S]*<div class="collapse-block/)
    expect(render(SectionPanel, { props: { node: entitiesSection() } }).body).not.toContain('Reload from disk')
  })

  it('блок сервиса: поле имени, шаблон, переход, корзина и ссылки разделов', () => {
    const [shop, maker] = home(homeServices()).split('<div class="collapse-block').slice(1)
    expect(shop).toMatch(/value="shop"[\s\S]*>go<[\s\S]*aria-label="Go to service"[\s\S]*aria-label="Delete service"[\s\S]*>API<\/a>[\s\S]*>Tables<\/a>/)
    expect(maker).toMatch(/<input[^>]*value="maker-gui"[^>]*disabled|<input[^>]*disabled[^>]*value="maker-gui"/)
    expect(maker).toContain('aria-label="Go to service"')
    expect(maker).not.toContain('Delete service')
    expect(maker).toContain('Nothing yet.')
  })

  it('шаблон — select: активен у пустого сервиса, заблокирован у фиксированного и непустого', () => {
    const select = (services: TreeService[]) => /<select[^>]*>/.exec(home(services))?.[0] ?? ''
    const ent: TreeEntity = { draft: true, errors: [], id: 'e', saved_name: '', name: '', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }
    expect(select([homeService({ has_entities: true })])).toContain('aria-label="Template"')
    expect(select([homeService({ has_entities: true })])).not.toContain('disabled')
    expect(select([homeService({ fixed: true, template: 'maker' })])).toContain('disabled')
    expect(select([homeService({ has_entities: true, entities: [ent] })])).toContain('disabled')
  })

  it('без сервисов — «Nothing yet.»', () => {
    expect(home([])).toContain('Nothing yet.')
  })
})

describe('SectionPanel: страница API — подразделы со счётчиками и переходом (№15.4)', () => {
  function apiNode(): TreeNode {
    const file = { id: 'f', saved_name: '', name: 'user', draft: false, errors: [], dtos: [{ source_id: null, id: 'd', saved_name: '', name: 'UserCreate', fields: [], draft: false, errors: [] }] }
    const svc: TreeService = { has_clients: false, clients: [], draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_api: true, requests: [file], responses: [],
      fixed: false, entities: [], controllers: [{ draft: false, errors: [], id: 'c', saved_name: '', name: 'item', path: '/api/item', endpoints: [] }],
    }
    const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'api')
    if (!node) throw new Error('нет раздела API')
    return node
  }

  it('Controllers, Requests и Responses со счётчиками, без кнопки «+»', () => {
    const html = strip(render(SectionPanel, { props: { node: apiNode() } }).body)
    expect(html).toMatch(/>Controllers<\/a>\s*<span class="cell[^"]*">· 1<\/span>/)
    expect(html).toMatch(/>Requests<\/a>\s*<span class="cell[^"]*">· 1<\/span>/)
    expect(html).toMatch(/>Responses<\/a>\s*<span class="cell[^"]*">· 0<\/span>/)
    expect(html).not.toContain('aria-label="Add')
  })
})
