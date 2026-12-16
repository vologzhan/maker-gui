import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'

const mocks = vi.hoisted(() => ({ migrate: vi.fn(), get: vi.fn() }))
vi.mock('../api/controller/service', () => ({ service: { migrate: mocks.migrate } }))
vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.get } }))

import { menuGroups, menuItems } from './nodeActions'
import { applyMigration, migrationOf } from './migration'
import { migrationErrors } from './migrationErrors.svelte'
import { toasts } from './toasts.svelte'
import { buildTree, flatten, type TreeNode } from './tree'

const shop: TreeService = { clients: [], has_clients: false, draft: false, errors: [],
  id: 'shop', name: 'shop', template: 'go', has_entities: false, has_api: true, requests: [], responses: [],
  fixed: false, entities: [], has_migrations: true, has_docker: false, saved_name: '',
  controllers: [{ draft: false, errors: [],
    id: 'ctl', saved_name: '', name: 'item', path: '/api/item',
    endpoints: [{ retries: null, source_id: null, timeout_ms: null, id: 'ep', saved_name: '', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, errors: [], request_id: null, response_id: null }],
  }],
  migration: { name: '20260101000000', up: 'CREATE TABLE t();', down: 'DROP TABLE t;' },
}

const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [shop] }

function find(name: string): TreeNode {
  const hit = flatten(buildTree(data)).find((n) => n.name === name)
  if (!hit) throw new Error(`нет узла ${name}`)
  return hit
}

describe('меню сервиса (FAQ 27)', () => {
  it('есть непримененная миграция — «Apply migrations» активен', () => {
    const items = menuItems(find('shop'))
    expect(items).toEqual(expect.arrayContaining([expect.objectContaining({ label: 'Apply migrations', op: 'run', disabled: false })]))
  })

  it('непримененной миграции нет — «Apply migrations» серый (disabled)', () => {
    const node = find('shop')
    const items = menuItems({ ...node, data: { ...shop, migration: null } })
    expect(items).toEqual(expect.arrayContaining([expect.objectContaining({ label: 'Apply migrations', disabled: true })]))
  })

  it('«Apply migrations» — в своей группе «Migration» перед «Docker»; Rename/Delete — в последнем блоке «Service»', () => {
    const groups = menuGroups({ ...find('shop'), data: { ...shop, has_docker: true } })
    expect(groups.map((g) => g.title)).toEqual(['Migration', 'Docker', 'Service'])
    expect(groups[0].items.map((i) => i.label)).toEqual(['Apply migrations'])
    expect(groups[2].items.map((i) => i.label)).toEqual(['Rename', 'Delete'])
  })

  it('у сервиса без миграций (набор maker) пункта нет', () => {
    const node = find('shop')
    const items = menuItems({ ...node, data: { ...shop, has_migrations: false, has_docker: false } })
    expect(items.map((i) => i.label)).not.toContain('Apply migrations')
  })
})

describe('applyMigration (FAQ 27)', () => {
  beforeEach(() => {
    mocks.migrate.mockReset()
    mocks.get.mockReset().mockResolvedValue(data)
    toasts.splice(0)
    for (const k of Object.keys(migrationErrors)) delete migrationErrors[k]
  })

  it('из меню: ошибка — в плашке сервиса и в тосте (выбран может быть другой сервис)', async () => {
    mocks.migrate.mockRejectedValue(new Error('make: *** [migrate-up] Error 1'))
    await applyMigration(find('shop'), true)
    expect(migrationErrors.shop).toBe('make: *** [migrate-up] Error 1')
    expect(toasts.map((t) => [t.text, t.error])).toEqual([['make: *** [migrate-up] Error 1', true]])
  })

  it('из меню: успех — тост', async () => {
    mocks.migrate.mockResolvedValue({})
    await applyMigration(find('shop'), true)
    expect(toasts.map((t) => [t.text, t.error])).toEqual([['Migrations of service shop applied', false]])
  })

  it('из плашки: ошибка только в плашке', async () => {
    mocks.migrate.mockRejectedValue(new Error('boom'))
    expect(await applyMigration(find('shop'))).toBe(false)
    expect(migrationErrors.shop).toBe('boom')
    expect(toasts).toEqual([])
  })

  it('успех — true, прежняя ошибка сброшена', async () => {
    migrationErrors.shop = 'old'
    mocks.migrate.mockResolvedValue({})
    expect(await applyMigration(find('shop'))).toBe(true)
    expect(migrationErrors.shop).toBeUndefined()
  })
})

describe('migrationOf (FAQ 20–21)', () => {
  it('для endpoint возвращает миграцию его сервиса', () => {
    expect(migrationOf(find('list'))).toEqual(shop.migration)
  })

  it('для сервиса — его миграцию, без миграции — null', () => {
    expect(migrationOf(find('shop'))?.name).toBe('20260101000000')
    expect(migrationOf({ ...find('shop'), data: { ...shop, migration: null } })).toBeNull()
  })
})
