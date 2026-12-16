import { beforeEach, describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { migrationErrors } from '../migrationErrors.svelte'
import { treeStore } from '../state.svelte'
import { buildTree, flatten, type TreeNode } from '../tree'
import Panel from './Panel.svelte'

const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'a', name: 'shop', template: 'go', has_entities: true, has_api: true, requests: [], responses: [], fixed: false,
  entities: [{ draft: false, errors: [], id: 'e', saved_name: '', name: 'product', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }],
  controllers: [{ draft: false, errors: [], id: 'c', saved_name: '', name: 'item', path: '/api/item', endpoints: [] }],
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
    expect(html).toContain('aria-label="Go to service"')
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

describe('Panel: миграция не в шапке, а блоком Migration на странице сервиса', () => {
  const withMigration = () =>
    buildTree({ ...data, services: [{ ...svc, has_migrations: true, migration: { name: '20260101000000', up: 'CREATE TABLE t();', down: 'DROP TABLE t;' } }] })

  it('шапка — только стрелка назад', () => {
    treeStore.roots = withMigration()
    treeStore.selected = find('entity')
    const html = render(Panel).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html).toMatch(/<div class="header[^"]*">\s*<button[^>]*>← Tables<\/button>\s*<\/div>/)
    expect(html).not.toContain('20260101000000')
  })

  it('страница сервиса: блок Migration с именем и SQL', () => {
    treeStore.roots = withMigration()
    treeStore.selected = find('service')
    const html = render(Panel).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html).toContain('<h3>Migration</h3>')
    expect(html).toContain('20260101000000')
    expect(html).toContain('CREATE TABLE t();')
    expect(html).toContain('DROP TABLE t;')
    expect(html).toContain('Apply migrations')
  })

  it('сервис без миграций в шаблоне — блока нет', () => {
    treeStore.selected = find('service')
    expect(render(Panel).body.replace(/<!--[\s\S]*?-->/g, '')).not.toContain('<h3>Migration</h3>')
  })

  it('ошибка миграции — сразу под кнопкой Apply migrations, до SQL', () => {
    treeStore.roots = withMigration()
    treeStore.selected = find('service')
    migrationErrors.a = 'boom: EOF'
    try {
      const html = render(Panel).body
      const button = html.indexOf('Apply migrations')
      const error = html.indexOf('boom: EOF')
      expect(button).toBeGreaterThan(-1)
      expect(error).toBeGreaterThan(button)
      expect(error).toBeLessThan(html.indexOf('CREATE TABLE t();'))
    } finally {
      delete migrationErrors.a
    }
  })
})

describe('Panel: раздел Clients показывает клиентов', () => {
  it('на странице раздела — строки клиентов и «Add client»', () => {
    const client = { id: 'k', name: 'users', saved_name: 'users', source: 'users', source_id: 'u', url: '', timeout_ms: 10000, retries: 0, endpoints: [], requests: [], responses: [], stale: [], draft: false, errors: [] }
    treeStore.roots = buildTree({ ...data, services: [{ ...svc, has_clients: true, clients: [client] }] })
    treeStore.selected = find('clients')
    const html = render(Panel).body
    expect(html).toContain('users')
    expect(html).toContain('Add client')
  })
})
