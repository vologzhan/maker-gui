import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import { migrationErrors } from '../migrationErrors.svelte'
import MigrationBanner from './MigrationBanner.svelte'

const shop = (migration: TreeService['migration']): TreeService => ({
  default_name: false, has_migrations: true, id: 'shop', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
  has_fields: false, fixed: false, entities: [],
  controllers: [{
    default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [],
    endpoints: [{ default_name: false, id: 'ep', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }],
  }],
  migration,
})

function endpointNode(migration: TreeService['migration']): TreeNode {
  const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [shop(migration)] }
  const node = flatten(buildTree(data)).find((n) => n.name === 'list')
  if (!node) throw new Error('нет endpoint')
  return node
}

describe('MigrationBanner (FAQ 20–21)', () => {
  it('на узле сервиса с миграцией — имя, кнопка «Применить»', () => {
    const html = render(MigrationBanner, { props: { node: endpointNode({ name: '20260101000000', up: 'x', down: 'y' }) } }).body
    expect(html).toContain('Непримененная миграция 20260101000000')
    expect(html).toContain('Применить')
  })

  it('без миграции и ошибки — ничего не выводит', () => {
    const html = render(MigrationBanner, { props: { node: endpointNode(null) } }).body
    expect(html).not.toContain('Непримененная миграция')
  })

  it('одна строка; SQL скрыт — всплывающего блока нет', () => {
    const html = render(MigrationBanner, { props: { node: endpointNode({ name: '20260101000000', up: 'x', down: 'y' }) } }).body
    expect(html).toContain('Показать SQL')
    expect(html).not.toContain('class="popup')
  })

  it('ошибка применения — красная «Показать Error» после «Показать SQL»; текст ошибки скрыт', () => {
    migrationErrors.shop = 'boom: relation exists'
    try {
      const html = render(MigrationBanner, { props: { node: endpointNode({ name: '20260101000000', up: 'x', down: 'y' }) } }).body
      expect(html.indexOf('Показать Error')).toBeGreaterThan(html.indexOf('Показать SQL'))
      expect(html).toMatch(/<button class="link toggle[^"]*\bdanger\b[^"]*" aria-label="Показать Error"/)
      expect(html).not.toContain('boom: relation exists')
    } finally {
      delete migrationErrors.shop
    }
  })

  it('без ошибки «Показать Error» нет', () => {
    const html = render(MigrationBanner, { props: { node: endpointNode({ name: '20260101000000', up: 'x', down: 'y' }) } }).body
    expect(html).not.toContain('Error')
  })
})
