import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import RemoveNodeButton from './RemoveNodeButton.svelte'

/** SSR вставляет комментарии `<!---->` между узлами: для проверок разметки убираем их. */
const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function treeOf(over: Partial<TreeService> = {}): TreeNode[] {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_controllers: false,
    has_fields: true, fixed: false, entities: [{ default_name: false, id: 'e', name: 'users', attributes: [], m2m: false, relations: [] }],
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
    expect(html).toContain('aria-label="Удалить таблицу"')
  })

  it('фиксированный сервис (menu none): кнопки нет', () => {
    const html = strip(render(RemoveNodeButton, { props: { node: nodeOf('service', { fixed: true }) } }).body)
    expect(html).not.toContain('aria-label=')
  })

  it('нефиксированный сервис: кнопка «Удалить сервис»', () => {
    const html = strip(render(RemoveNodeButton, { props: { node: nodeOf('service') } }).body)
    expect(html).toContain('aria-label="Удалить сервис"')
  })
})
