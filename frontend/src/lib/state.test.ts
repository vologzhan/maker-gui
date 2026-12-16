import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'

const get = vi.hoisted(() => vi.fn())
vi.mock('../api/controller/tree', () => ({ tree: { get } }))

import { TreeStore } from './state.svelte'
import { flatten, type TreeNode } from './tree'

const byKind = (store: TreeStore, kind: TreeNode['kind']): TreeNode => {
  const hit = flatten(store.roots).find((n) => n.kind === kind)
  if (!hit) throw new Error(`нет узла ${kind}`)
  return hit
}

function service(ctlId: string, epId: string): TreeService {
  return { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc',
    name: 'maker-gui',
    template: 'maker',
    has_entities: false,
    has_api: true, requests: [], responses: [],
    fixed: true,
    entities: [],
    controllers: [
      { draft: false, errors: [], 
        id: ctlId,
        saved_name: '', name: 'field',
        path: '/api/field',
        endpoints: [{ retries: null, source_id: null, timeout_ms: null, id: epId, saved_name: '', name: 'create', method: 'Post', path: '/', full_path: '/api/field', draft: false, errors: [], request_id: null, response_id: null }],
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
    store.selected = byKind(store, 'endpoint')
    expect(store.selected.name).toBe('create')

    get.mockResolvedValueOnce(response(service('c2', 'e2')))
    await store.reload()

    expect(store.selected?.id).toBe('e2')
    expect(store.selected?.name).toBe('create')
  })

  it('сбой записи: id новые, в имени — черновик — страница та же, по имени на диске', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    store.selected = byKind(store, 'endpoint')

    const next = service('c2', 'e2')
    Object.assign(next.controllers[0], { name: 'draft_parent', saved_name: 'field' })
    Object.assign(next.controllers[0].endpoints[0], { name: 'draft_name', saved_name: 'create' })
    get.mockResolvedValueOnce(response(next))
    await store.reload()

    expect(store.selected?.id).toBe('e2')
    expect(store.selected?.name).toBe('draft_name')
    expect(store.selected?.path).toEqual(['maker-gui', 'api', 'controllers', 'field', 'create'])
  })

  it('старый адрес переписывается на новый; переименование записано — адрес новый, без записи в истории', async () => {
    const replaceState = vi.fn()
    vi.stubGlobal('location', { hash: '#maker-gui/controllers/field', pathname: '/', search: '' })
    vi.stubGlobal('history', { state: null, replaceState })
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    expect(replaceState).toHaveBeenCalledWith(null, '', '#maker-gui/api/controllers/field')
    replaceState.mockClear()

    const next = service('c1', 'e1')
    next.controllers[0].name = 'renamed'
    get.mockResolvedValueOnce(response(next))
    await store.reload()
    expect(replaceState).toHaveBeenCalledWith(null, '', '#maker-gui/api/controllers/renamed')
    vi.unstubAllGlobals()
  })

  it('если узла нет, выбирается ближайший существующий родитель', async () => {
    const store = new TreeStore()
    get.mockResolvedValueOnce(response(service('c1', 'e1')))
    await store.reload()
    store.selected = byKind(store, 'controller')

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
    const api = svc.children[0]
    const section = api.children[0]
    const ctl = section.children[0]
    store.toggle(root)
    expect(store.isExpanded(root)).toBe(false)

    store.select(ctl)

    expect(store.isExpanded(root)).toBe(true)
    expect(store.isExpanded(svc)).toBe(true)
    expect(store.isExpanded(api)).toBe(true)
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

describe('TreeStore: порядок списков', () => {
  type Named = [id: string, name: string]

  function tree(controllers: Named[], endpoints: Named[] = [], dtos: Named[] = []): TreeGet {
    const s = service('c', 'e')
    const [base] = s.controllers
    const [ep] = base.endpoints
    s.controllers = controllers.map(([id, name]) => ({
      ...base,
      id,
      name,
      endpoints: endpoints.map(([epId, epName]) => ({ ...ep, id: epId + id, name: epName })),
    }))
    s.requests = [{ id: 'f', saved_name: '', name: 'file', draft: false, errors: [],
      dtos: dtos.map(([dtoId, dtoName]) => ({ source_id: null, id: dtoId, saved_name: '', name: dtoName, fields: [], draft: false, errors: [] })) }]
    return response(s)
  }

  const section = (store: TreeStore) => byKind(store, 'controllers')
  const requests = (store: TreeStore) => byKind(store, 'dtoSection')
  const names = (store: TreeStore) => section(store).children.map((c) => c.name)

  async function opened(...data: TreeGet[]): Promise<TreeStore> {
    const store = new TreeStore()
    get.mockResolvedValueOnce(data[0])
    await store.reload()
    store.select(section(store))
    for (const next of data.slice(1)) {
      get.mockResolvedValueOnce(next)
      await store.reload()
    }
    return store
  }

  const before = tree([['1', 'a'], ['2', 'b']])
  const renamed = tree([['2', 'b'], ['1', 'z']])
  const added = tree([['3', 'aa'], ['2', 'b'], ['1', 'z']])

  it('переименованный элемент остаётся на месте, новый — внизу', async () => {
    expect(names(await opened(before, renamed))).toEqual(['z', 'b'])
    expect(names(await opened(before, renamed, added))).toEqual(['z', 'b', 'aa'])
  })

  it('удалённый элемент не сбивает порядок остальных', async () => {
    const store = await opened(before, added, tree([['3', 'aa'], ['1', 'z']]))
    expect(names(store)).toEqual(['z', 'aa'])
  })

  it('выбор той же страницы порядок не меняет, повторный заход — сортирует', async () => {
    const store = await opened(before, added)
    store.select(section(store))
    expect(names(store)).toEqual(['z', 'b', 'aa'])

    store.select(section(store).children[0])
    expect(names(store)).toEqual(['z', 'b', 'aa'])

    store.select(section(store))
    expect(names(store)).toEqual(['aa', 'b', 'z'])
    expect(store.selected).toBe(section(store))
  })

  it('endpoint и Dto держат место до повторного захода', async () => {
    const store = await opened(
      tree([['1', 'a']], [['x', 'a'], ['y', 'b']], [['p', 'a'], ['q', 'b']]),
      tree([['1', 'a']], [['y', 'b'], ['x', 'z']], [['q', 'b'], ['p', 'z']]),
    )
    const lists = () => [section(store).children[0].children.map((e) => e.name), requests(store).children[0].children.map((d) => d.name)]
    expect(lists()).toEqual([['z', 'b'], ['z', 'b']])
    store.select(section(store).children[0])
    expect(lists()[0]).toEqual(['b', 'z'])
    store.select(requests(store).children[0])
    expect(lists()[1]).toEqual(['b', 'z'])
  })
})
