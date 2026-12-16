import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeNode } from './tree'
import type { TreeField } from '../api/response/tree'

const mocks = vi.hoisted(() => ({
  epUpdate: vi.fn(),
  epDelete: vi.fn(),
  svcUpdate: vi.fn(),
  svcDelete: vi.fn(),
  fieldUpdate: vi.fn(),
}))

vi.mock('../api/controller/endpoint', () => ({ endpoint: { create: vi.fn(), update: mocks.epUpdate, delete: mocks.epDelete } }))
vi.mock('../api/controller/field', () => ({ field: { create: vi.fn(), update: mocks.fieldUpdate, delete: vi.fn() } }))
vi.mock('../api/controller/service', () => ({ service: { create: vi.fn(), update: mocks.svcUpdate, delete: mocks.svcDelete } }))

import { removeNode, renameWith, writeChange, writeField } from './actions'
import { confirmLinked, linkedChange } from './linkedChange.svelte'

const external = { id: 'cl', kind: 'client', text: 'billing', causes: ['ep'], service: 'shop' }
const onlyExternal = { version: 'v1', links: [], endpoints: [], manual: [], external: [external] }

const endpointNode = { key: 'ep', kind: 'endpoint', id: 'ep', name: 'get', path: [], menu: 'full', draft: false, errors: [], section: null, parent: null, children: [], data: { id: 'ep', name: 'get', saved_name: 'get' } } as unknown as TreeNode

beforeEach(() => {
  vi.clearAllMocks()
  linkedChange.active = null
})

describe('окно связанных изменений в записях', () => {
  it('только external, без строк: окно открывается и пустой выбор уходит с версией', async () => {
    mocks.epUpdate.mockResolvedValueOnce({ errors: [], linked: onlyExternal }).mockResolvedValueOnce({ errors: [], linked: null })
    const send = (version: string, choices: { id: string; action: string }[]) => mocks.epUpdate({ version, choices })

    const pending = writeChange('endpoint', 'get', 'ep', send)
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())

    expect(linkedChange.active?.notes.map((n) => [n.group, n.text])).toEqual([['external', 'Service: shop, billing']])
    await confirmLinked()

    expect(mocks.epUpdate).toHaveBeenLastCalledWith({ version: 'v1', choices: [] })
    await expect(pending).resolves.toEqual({ errors: [] })
  })

  it('без связанных изменений окно не открывается', async () => {
    mocks.epUpdate.mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [], endpoints: [], manual: [], external: [] } })
    await expect(writeChange('endpoint', 'get', 'ep', (version, choices) => mocks.epUpdate({ version, choices }))).resolves.toEqual({ errors: [] })
    expect(linkedChange.active).toBeNull()
  })

  it('переименование сервиса с external открывает окно с названием и отправляет выбор', async () => {
    mocks.svcUpdate.mockResolvedValueOnce({ errors: [], linked: onlyExternal }).mockResolvedValueOnce({ errors: [], linked: null })
    const pending = renameWith('service', 'shop', 'store', 'svc', (version, choices) => mocks.svcUpdate({ version, choices }))
    await vi.waitFor(() => expect(linkedChange.active?.title).toBe('Rename service "shop" to "store"?'))
    await confirmLinked()
    expect(mocks.svcUpdate).toHaveBeenLastCalledWith({ version: 'v1', choices: [] })
    await pending
  })

  it('удаление endpoint: предпросмотр с preview, затем удаление с выбором', async () => {
    mocks.epDelete.mockResolvedValueOnce({ linked: onlyExternal }).mockResolvedValueOnce({ linked: null })
    const pending = removeNode(endpointNode)
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(mocks.epDelete).toHaveBeenNthCalledWith(1, { id: 'ep', preview: true, version: '', choices: [] })
    await confirmLinked()
    expect(mocks.epDelete).toHaveBeenLastCalledWith({ id: 'ep', preview: false, version: 'v1', choices: [] })
    await pending
  })

  it('поле: смена имени открывает окно переименования, смена типа — окно изменения', async () => {
    const f = { id: 'f1', name: 'title', saved_name: 'title', type: 'text', saved_type: 'text' } as unknown as TreeField
    mocks.fieldUpdate.mockResolvedValueOnce({ errors: [], linked: onlyExternal }).mockResolvedValueOnce({ errors: [], linked: null })
    const renamed = writeField(f, { name: 'caption' })
    await vi.waitFor(() => expect(linkedChange.active?.title).toBe('Rename field "title" to "caption"?'))
    await confirmLinked()
    await renamed

    mocks.fieldUpdate.mockResolvedValueOnce({ errors: [], linked: onlyExternal }).mockResolvedValueOnce({ errors: [], linked: null })
    const changed = writeField(f, { type: 'int' })
    await vi.waitFor(() => expect(linkedChange.active?.title).toBe('Change field "title"?'))
    await confirmLinked()
    await changed
    expect(mocks.fieldUpdate).toHaveBeenLastCalledWith(expect.objectContaining({ version: 'v1', choices: [] }))
  })
})
