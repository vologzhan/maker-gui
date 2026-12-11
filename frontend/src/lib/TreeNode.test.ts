import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { buildTree, flatten, type TreeNode } from './tree'
import TreeNodeRow from './TreeNode.svelte'
import { icons } from './icons'

function controllerNode(): TreeNode {
  const svc = { has_migrations: false, migration: null, id: 'go', name: 'shop', template: 'go',
    has_entities: false, has_controllers: true, has_fields: false, fixed: false,
    entities: [], controllers: [{ id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [] }] }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controller')
  if (!node) throw new Error('нет контроллера')
  return node
}

function props(over: Record<string, unknown> = {}) {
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
    const svc = { has_migrations: false, migration: null, id: 'go', name: 'shop', template: 'go',
      has_entities: true, has_controllers: false, has_fields: false, fixed: false, controllers: [],
      entities: [{ id: 'pt', name: 'post_tag', attributes: [], m2m, relations: [] }] }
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
    const svc = { has_migrations: false, migration: null, id: 'go', name: 'shop', template: 'go',
      has_entities: true, has_controllers: true, has_fields: false, fixed: false,
      entities: [{ id: 'e', name: 'product', attributes: [], m2m: false, relations: [] }],
      controllers: [{ id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [
        { id: 'ep', name: 'get', method: 'GET', path: '/x', full_path: '/api/item/x', draft: false, missing: [], request: [], response: [] },
      ] }] }
    const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === kind)
    if (!node) throw new Error(`нет узла ${kind}`)
    return render(TreeNodeRow, { props: props({ node }) }).body
  }
  const iconPath = (html: string) => html.match(/<span class="kind-icon[^"]*"><svg[^>]*><path d="([^"]+)"/)?.[1] ?? null

  it('папка у Services, сервиса и разделов', () => {
    for (const kind of ['services', 'service', 'controllers', 'entities'] as const) expect(iconPath(rowOf(kind))).toBe(icons.folder.d)
  })

  it('«C» у контроллера, «T» у таблицы', () => {
    expect(iconPath(rowOf('controller'))).toBe(icons.controller.d)
    expect(iconPath(rowOf('entity'))).toBe(icons.table.d)
  })

  it('у endpoint значка нет', () => {
    expect(iconPath(rowOf('endpoint'))).toBeNull()
  })
})
