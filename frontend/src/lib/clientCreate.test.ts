import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeNode } from './tree'

const mocks = vi.hoisted(() => ({ clientCreate: vi.fn(), treeGet: vi.fn() }))

vi.mock('../api/controller/client', () => ({
  client: { create: mocks.clientCreate, update: vi.fn(), selection: vi.fn(), refresh: vi.fn(), delete: vi.fn() },
}))
vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.treeGet } }))

import { submitCreate } from './actions'
import { emptyValues, initialValues, MANUAL_SOURCE } from './createDialog'
import { clientCreates } from './nodeActions'

const section = { key: 'clients:blog', kind: 'clients', id: 'blog', name: 'Clients', path: [], menu: 'section', draft: false, errors: [], section: null, parent: null, children: [], data: null } as TreeNode

beforeEach(() => {
  vi.clearAllMocks()
  mocks.clientCreate.mockResolvedValue({})
  mocks.treeGet.mockResolvedValue({ templates: [], field_types: [], column_types: [], services: [] })
})

describe('создание клиента (№15, 31)', () => {
  it('ручной клиент: имя и адрес, без source_id, draft false', async () => {
    await submitCreate({ kind: 'client', anchor: section, sources: [] }, { ...emptyValues(), name: 'breed', source: MANUAL_SOURCE, url: 'http://breed:8080' })
    expect(mocks.clientCreate).toHaveBeenCalledWith({ service_id: 'blog', id: expect.any(String), name: 'breed', url: 'http://breed:8080', draft: false })
    expect(Object.keys(mocks.clientCreate.mock.calls[0][0])).not.toContain('source_id')
  })

  it('клиент к сервису с пустым адресом: url пустая строка, draft false', async () => {
    await submitCreate({ kind: 'client', anchor: section, sources: [{ id: 'auth', name: 'auth' }] }, { ...emptyValues(), name: 'auth', source: 'auth' })
    expect(mocks.clientCreate).toHaveBeenCalledWith({ service_id: 'blog', id: expect.any(String), name: 'auth', source_id: 'auth', url: '', draft: false })
  })

  it('клиент к сервису с введённым адресом: адрес уходит в теле', async () => {
    await submitCreate({ kind: 'client', anchor: section, sources: [{ id: 'auth', name: 'auth' }] }, { ...emptyValues(), name: 'auth', source: 'auth', url: 'http://auth:9000' })
    expect(mocks.clientCreate).toHaveBeenCalledWith({ service_id: 'blog', id: expect.any(String), name: 'auth', source_id: 'auth', url: 'http://auth:9000', draft: false })
  })

  it('без сервисов-источников ручной клиент доступен и выбран по умолчанию', () => {
    const actions = clientCreates(section)
    expect(actions).toHaveLength(1)
    expect(actions[0].request).toMatchObject({ kind: 'client', sources: [] })
    expect(initialValues({ kind: 'client', anchor: section, sources: [] }, []).source).toBe(MANUAL_SOURCE)
  })
})
