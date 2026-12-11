import { beforeEach, describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { treeStore } from '../state.svelte'
import { buildTree, flatten, type TreeNode } from '../tree'
import Panel from './Panel.svelte'

const svc: TreeService = { has_migrations: false, has_docker: false, migration: null,
  id: 'a', name: 'shop', template: 'go', has_entities: true, has_controllers: true, has_fields: false, fixed: false,
  entities: [{ id: 'e', name: 'product', attributes: [], m2m: false, relations: [] }],
  controllers: [{ id: 'c', name: 'item', path: '/api/item', dtos: [], endpoints: [] }],
}
const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [svc] }

function find(kind: TreeNode['kind']): TreeNode {
  const node = flatten(treeStore.roots).find((n) => n.kind === kind)
  if (!node) throw new Error(`нет узла ${kind}`)
  return node
}

beforeEach(() => {
  treeStore.roots = buildTree(data)
  treeStore.selected = null
})

describe('Panel: стрелка назад (TASK 2, FAQ 3, 6)', () => {
  it('без выбора — главная «Сервисы», стрелки нет', () => {
    const html = render(Panel).body
    expect(html).toContain('Services')
    expect(html).not.toContain('← ')
  })

  it('выбран корень «Services» — главная со списком сервисов, стрелки нет', () => {
    treeStore.selected = find('services')
    const html = render(Panel).body
    expect(html).toMatch(/class="home[ "]/)
    expect(html).toContain('shop')
    expect(html).not.toContain('← ')
  })

  it('таблица: стрелка «← Таблицы»', () => {
    treeStore.selected = find('entity')
    expect(render(Panel).body).toContain('← Tables')
  })

  it('сервис: стрелка «← Сервисы»', () => {
    treeStore.selected = find('service')
    expect(render(Panel).body).toContain('← Services')
  })
})

describe('Panel: шапка «← назад» с миграцией (страница не сдвигается)', () => {
  it('миграция — в шапке сразу за стрелкой назад, до содержимого страницы', () => {
    treeStore.roots = buildTree({ ...data, services: [{ ...svc, has_migrations: true, has_docker: false, migration: { name: '20260101000000', up: 'x', down: 'y' } }] })
    treeStore.selected = find('entity')
    const html = render(Panel).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html).toMatch(/<div class="header[^"]*">\s*<button[^>]*>← Tables<\/button>\s*<div class="migration[^"]*">\s*<div class="banner[^"]*">[\s\S]*?Unapplied migration 20260101000000/)
    expect(html.indexOf('Unapplied migration')).toBeLessThan(html.indexOf('>Columns<'))
  })

  it('без миграции шапка та же — со стрелкой назад', () => {
    treeStore.selected = find('entity')
    const html = render(Panel).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html).toMatch(/<div class="header[^"]*">\s*<button[^>]*>← Tables<\/button>\s*<\/div>/)
  })
})
