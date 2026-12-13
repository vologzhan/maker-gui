import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { buildTree, flatten, type TreeNode } from './tree'
import TreeNodeRow from './TreeNode.svelte'
import { icons } from './icons'

function controllerNode(): TreeNode {
  const svc = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null, id: 'go', name: 'shop', template: 'go',
    has_entities: false, has_api: true, requests: [], responses: [], fixed: false,
    entities: [], controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', endpoints: [] }] }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controller')
  if (!node) throw new Error('нет контроллера')
  return node
}

function props(over: Record<string, unknown> = { draft: false, errors: [],}) {
  const noop = () => {}
  return { node: controllerNode(), depth: 2, expanded: false, selected: false, renaming: false,
    onselect: noop, ontoggle: noop, oncontext: noop, onrename: noop, oncancelrename: noop, ...over }
}

describe('TreeNode: строка меню (FAQ 3)', () => {
  it('пока открыто меню, у строки рамка (класс menu-open)', () => {
    const html = render(TreeNodeRow, { props: props({ menuOpen: true }) }).body
    expect(html).toMatch(/class="row[^"]*\bmenu-open\b/)
  })

  it('без открытого меню рамки нет', () => {
    const html = render(TreeNodeRow, { props: props({ menuOpen: false }) }).body
    expect(html).not.toMatch(/class="row[^"]*\bmenu-open\b/)
  })

  it('признак открытого меню не меняет aria-selected', () => {
    const html = render(TreeNodeRow, { props: props({ menuOpen: true, selected: false }) }).body
    expect(html).toContain('aria-selected="false"')
    expect(html).not.toMatch(/class="row[^"]*\bselected\b/)
  })
})

describe('TreeNode: метка связки (FAQ 28)', () => {
  function entityRow(m2m: boolean) {
    const svc = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null, id: 'go', name: 'shop', template: 'go',
      has_entities: true, has_api: false, requests: [], responses: [], fixed: false, controllers: [],
      entities: [{ draft: false, errors: [], id: 'pt', saved_name: '', name: 'post_tag', attributes: [], m2m, link_columns: [], link_tables: [], relations: [] }] }
    const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'entity')
    if (!node) throw new Error('нет таблицы')
    return render(TreeNodeRow, { props: props({ node }) }).body
  }

  it('у связки в дереве серая метка m2m', () => {
    expect(entityRow(true)).toContain('m2m')
  })

  it('у обычной таблицы метки нет', () => {
    expect(entityRow(false)).not.toContain('m2m')
  })
})

describe('TreeNode: значок по типу узла', () => {
  function rowOf(kind: TreeNode['kind']): string {
    const svc = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null, id: 'go', name: 'shop', template: 'go',
      has_entities: true, has_api: true, responses: [], fixed: false,
      entities: [{ draft: false, errors: [], id: 'e', saved_name: '', name: 'product', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }],
      requests: [{ draft: false, errors: [], id: 'rf', saved_name: '', name: 'user', dtos: [{ draft: false, errors: [], id: 'rd', saved_name: '', name: 'UserCreate', fields: [] }] }],
      controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', endpoints: [
        { id: 'ep', saved_name: '', name: 'get', method: 'GET', path: '/x', full_path: '/api/item/x', draft: false, errors: [], request_id: null, response_id: null },
      ] }] }
    const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === kind)
    if (!node) throw new Error(`нет узла ${kind}`)
    return render(TreeNodeRow, { props: props({ node }) }).body
  }
  const iconPath = (html: string) => html.match(/<span class="kind-icon[^"]*"><svg[^>]*><path d="([^"]+)"/)?.[1] ?? null

  it('папка у Services, сервиса, разделов и контроллера', () => {
    for (const kind of ['services', 'service', 'controllers', 'entities', 'controller'] as const) expect(iconPath(rowOf(kind))).toBe(icons.folder.d)
  })

  it('«C» у endpoint, «T» у таблицы, «F» у файла, «D» у Dto', () => {
    expect(iconPath(rowOf('endpoint'))).toBe(icons.letterC.d)
    expect(iconPath(rowOf('entity'))).toBe(icons.letterT.d)
    expect(iconPath(rowOf('dtoFile'))).toBe(icons.letterF.d)
    expect(iconPath(rowOf('dto'))).toBe(icons.letterD.d)
  })
})

describe('TreeNode: черновик без подписи draft (FAQ 29.2)', () => {
  it('у черновика нет подписи draft, имя остаётся курсивом', () => {
    const html = render(TreeNodeRow, { props: props({ node: { ...controllerNode(), draft: true } }) }).body
    expect(html).not.toContain('>draft<')
    expect(html).toMatch(/class="name[^"]*\bdraft\b/)
  })
})
