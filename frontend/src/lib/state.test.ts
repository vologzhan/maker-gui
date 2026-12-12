import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'

const get = vi.hoisted(() => vi.fn())
vi.mock('../api/controller/tree', () => ({ tree: { get } }))

import { TreeStore } from './state.svelte'

function service(ctlId: string, epId: string): TreeService {
  return { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc',
    name: 'maker-gui',
    template: 'maker',
    has_entities: false,
    has_controllers: true,
    has_fields: false,
    fixed: true,
    entities: [],
    controllers: [
      { draft: false, errors: [], 
        id: ctlId,
        name: 'field',
        path: '/api/field',
        dtos: [],
        endpoints: [{ id: epId, name: 'create', method: 'Post', path: '/', full_path: '/api/field', draft: false, errors: [], request: [], response: [] }],
      },
    ],
  }
}

function response(s: TreeService): TreeGet {
  return { templates: ['maker'], field_types: [], column_types: [], services: [s] }
}

afterEach(() => {
  get.mockReset()
})

describe('TreeStore.reload', () => {
  it('после смены id выбор восстанавливается по пути из имён', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    store.selected = store.roots[0].children[0].children[0].children[0].children[0]
    expect(store.selected.name).toBe('create')

    get.mockResolvedValueOnce(response(service('c2', 'e2')))
    await store.reload()

    expect(store.selected?.id).toBe('e2')
    expect(store.selected?.name).toBe('create')
  })

  it('если узла нет, выбирается ближайший существующий родитель', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    store.selected = store.roots[0].children[0].children[0].children[0]

    get.mockResolvedValueOnce({ templates: [], field_types: [], column_types: [], services: [] })
    await store.reload()

    expect(store.selected?.kind).toBe('services')
  })
})

describe('TreeStore.onHashChange', () => {
  it('хэш на бывший узел поля ведёт к его endpoint (FAQ 12)', async () => {
    vi.stubGlobal('location', { hash: '#maker-gui/controllers/field/create/request/name' })
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()

    store.onHashChange()

    expect(store.selected?.kind).toBe('endpoint')
    expect(store.selected?.name).toBe('create')
    vi.unstubAllGlobals()
  })
})

describe('TreeStore.select', () => {
  it('выбор узла раскрывает его и свёрнутые ветки над ним', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    const root = store.roots[0]
    const svc = root.children[0]
    const section = svc.children[0]
    const ctl = section.children[0]
    store.toggle(root)
    expect(store.isExpanded(root)).toBe(false)

    store.select(ctl)

    expect(store.isExpanded(root)).toBe(true)
    expect(store.isExpanded(svc)).toBe(true)
    expect(store.isExpanded(section)).toBe(true)
    expect(store.isExpanded(ctl)).toBe(true)
  })

  it('перечитывание дерева не раскрывает ветку, свёрнутую после выбора', async () => {
    const store = new TreeStore()
    get.mockResolvedValue(response(service('c1', 'e1')))
    await store.reload()
    const svc = store.roots[0].children[0]
    store.select(svc)
    store.toggle(store.roots[0])

    await store.reload()

    expect(store.isExpanded(store.roots[0])).toBe(false)
  })
})

describe('TreeStore.toggle', () => {
  it('корень «Services» раскрыт по умолчанию и сворачивается', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    const root = store.roots[0]

    expect(store.isExpanded(root)).toBe(true)
    store.toggle(root)
    expect(store.isExpanded(root)).toBe(false)
    store.toggle(root)
    expect(store.isExpanded(root)).toBe(true)
  })

  it('раскрытие переключается и держится по пути узла', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    const svc = store.roots[0].children[0]

    expect(store.isExpanded(svc)).toBe(false)
    store.toggle(svc)
    expect(store.isExpanded(svc)).toBe(true)
    store.toggle(svc)
    expect(store.isExpanded(svc)).toBe(false)
  })

  it('свёрнутый узел при повторном раскрытии показывает детей свёрнутыми', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    const svc = store.roots[0].children[0]
    const section = svc.children[0]

    store.toggle(svc)
    store.toggle(section)
    expect(store.isExpanded(section)).toBe(true)
    store.toggle(svc)
    store.toggle(svc)
    expect(store.isExpanded(svc)).toBe(true)
    expect(store.isExpanded(section)).toBe(false)
  })
})
