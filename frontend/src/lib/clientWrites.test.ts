import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeClient, TreeEndpoint } from '../api/response/tree'

const mocks = vi.hoisted(() => ({
  clientUpdate: vi.fn(),
  epUpdate: vi.fn(),
}))

vi.mock('../api/controller/client', () => ({
  client: { create: vi.fn(), update: mocks.clientUpdate, selection: vi.fn(), refresh: vi.fn(), delete: vi.fn() },
}))
vi.mock('../api/controller/endpoint', () => ({ endpoint: { create: vi.fn(), update: mocks.epUpdate, delete: vi.fn() } }))

import { renameClient, writeEndpointSettings } from './actions'
import { confirmLinked, linkedChange } from './linkedChange.svelte'

const blog: TreeClient = { id: 'cl', name: 'billing', saved_name: 'blog', source: 'shop', source_id: 'shop', url: 'http://x', timeout_ms: 10000, retries: 0,
  endpoints: [], requests: [], responses: [], stale: [], draft: false, errors: [] }

const methodOf: TreeEndpoint = { id: 'mine', name: 'get', saved_name: 'get', method: 'GET', path: '/user', full_path: '/user', draft: false,
  request_id: null, response_id: null, errors: [], source_id: 'src-ep', timeout_ms: 3000, retries: 2 }

beforeEach(() => {
  vi.clearAllMocks()
  linkedChange.active = null
})

describe('переименование клиента со связанными строками (№32, 44)', () => {
  it('в ответе есть строка ключа env: окно открывается и показывает её', async () => {
    const envRow = { id: 'BLOG_URL', text: 'BLOG_URL', kind: 'env', actions: ['rename', 'keep'], default: 'rename', causes: ['cl'], draft: false, service: 'blog' }
    mocks.clientUpdate
      .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [envRow], endpoints: [], manual: [], external: [] } })
      .mockResolvedValueOnce({ errors: [], linked: null })

    const pending = renameClient(blog, 'billing')
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())

    expect(linkedChange.active?.links.map((l) => [l.kind, l.text])).toEqual([['env', 'BLOG_URL']])
    await confirmLinked()
    await pending
    expect(mocks.clientUpdate).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'cl', name: 'billing', version: 'v1' }))
  })
})

describe('настройки метода клиента (№40, 43)', () => {
  it('пишется по id метода клиента, а не по id endpoint источника', async () => {
    mocks.epUpdate.mockResolvedValueOnce({ errors: [], linked: null })
    await writeEndpointSettings(methodOf, { timeout_ms: 5000 })
    expect(mocks.epUpdate).toHaveBeenCalledWith(expect.objectContaining({ id: 'mine', timeout_ms: 5000, retries: 2 }))
    expect(mocks.epUpdate).not.toHaveBeenCalledWith(expect.objectContaining({ id: 'src-ep' }))
  })

  it('очистка поля: в теле нет timeout_ms (значение клиента), второе поле остаётся текущим', async () => {
    mocks.epUpdate.mockResolvedValueOnce({ errors: [], linked: null })
    await writeEndpointSettings(methodOf, { timeout_ms: undefined })
    const sent = mocks.epUpdate.mock.calls[0][0]
    expect(JSON.parse(JSON.stringify(sent))).not.toHaveProperty('timeout_ms')
    expect(sent).toEqual(expect.objectContaining({ id: 'mine', name: 'get', method: 'GET', path: '/user', retries: 2 }))
  })
})
