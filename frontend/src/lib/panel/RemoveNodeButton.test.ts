import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import RemoveNodeButton from './RemoveNodeButton.svelte'

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function treeOf(over: Partial<TreeService> = {}): TreeNode[] {
  const svc: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_api: false, requests: [], responses: [],
    fixed: false, entities: [{ draft: false, errors: [], id: 'e', saved_name: '', name: 'users', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }],
    controllers: [], ...over,
  }
  const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }
  return flatten(buildTree(data))
}

function nodeOf(kind: TreeNode['kind'], over: Partial<TreeService> = {}): TreeNode {
  const node = treeOf(over).find((n) => n.kind === kind)
  if (!node) throw new Error(`нет узла ${kind}`)
  return node
}

describe('RemoveNodeButton: общая корзина узла (TASK 13)', () => {
  it('узел таблицы: кнопка «Удалить таблицу»', () => {
    const html = strip(render(RemoveNodeButton, { props: { node: nodeOf('entity') } }).body)
    expect(html).toContain('aria-label="Delete table"')
  })

  it('фиксированный сервис (menu none): кнопки нет', () => {
    const html = strip(render(RemoveNodeButton, { props: { node: nodeOf('service', { fixed: true }) } }).body)
    expect(html).not.toContain('aria-label=')
  })

  it('нефиксированный сервис: кнопка «Удалить сервис»', () => {
    const html = strip(render(RemoveNodeButton, { props: { node: nodeOf('service') } }).body)
    expect(html).toContain('aria-label="Delete service"')
  })
})
