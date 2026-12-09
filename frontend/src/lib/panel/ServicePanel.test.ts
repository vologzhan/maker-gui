import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import ServicePanel from './ServicePanel.svelte'

function serviceNode(fixed: boolean, over: Partial<TreeService> = {}): TreeNode {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: true, route_paths: true, shared_types: true, fixed, entities: [], controllers: [], ...over,
  }
  const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }
  const node = flatten(buildTree(data)).find((n) => n.kind === 'service')
  if (!node) throw new Error('нет узла сервиса')
  return node
}

describe('ServicePanel: кнопка удаления в шапке (TASK 10, 11, FAQ 8)', () => {
  it('нефиксированный сервис: «Удалить сервис» сразу после заголовка', () => {
    const html = render(ServicePanel, { props: { node: serviceNode(false) } }).body
    expect(html).toMatch(/<h2>maker-gui<\/h2>(?:\s*<[^>]+>)*\s*Удалить сервис/)
  })

  it('фиксированный сервис: кнопки удаления нет', () => {
    const html = render(ServicePanel, { props: { node: serviceNode(true) } }).body
    expect(html).not.toContain('Удалить сервис')
  })
})

describe('ServicePanel: подменю разделов (TASK 2, FAQ 4)', () => {
  it('со всеми разделами: ссылки «Контроллеры» и «Таблицы»', () => {
    const html = render(ServicePanel, { props: { node: serviceNode(false, { has_entities: true }) } }).body
    expect(html).toContain('>Контроллеры<')
    expect(html).toContain('>Таблицы<')
  })

  it('без таблиц: ссылки «Таблицы» нет', () => {
    const html = render(ServicePanel, { props: { node: serviceNode(false, { has_entities: false }) } }).body
    expect(html).toContain('>Контроллеры<')
    expect(html).not.toContain('>Таблицы<')
  })
})
