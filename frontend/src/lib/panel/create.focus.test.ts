import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ service: vi.fn(), column: vi.fn(), endpoint: vi.fn(), reload: vi.fn(), focusRow: vi.fn() }))
vi.mock('../../api/controller/service', () => ({ service: { create: mocks.service } }))
vi.mock('../../api/controller/attribute', () => ({ attribute: { create: mocks.column } }))
vi.mock('../../api/controller/endpoint', () => ({ endpoint: { create: mocks.endpoint } }))
vi.mock('../state.svelte', () => ({ treeStore: { reload: mocks.reload, columnTypes: [], templates: [], roots: [] } }))
vi.mock('../focusRow', () => ({ focusRow: mocks.focusRow }))

import { addColumn, addDraftEndpoint, addDraftService } from './create'

beforeEach(() => {
  vi.resetAllMocks()
  mocks.service.mockResolvedValue({ errors: [] })
  mocks.column.mockResolvedValue({ errors: [] })
  mocks.endpoint.mockResolvedValue({ errors: [] })
  mocks.reload.mockResolvedValue(undefined)
})

describe('фокус на новой строке', () => {
  it('узел дерева — по ключу узла, после перезагрузки дерева', async () => {
    await addDraftService()
    expect(mocks.focusRow).toHaveBeenCalledWith(`service:${mocks.service.mock.calls[0][0].id}`)
    expect(mocks.reload.mock.invocationCallOrder[0]).toBeLessThan(mocks.focusRow.mock.invocationCallOrder[0])
  })

  it('строка таблицы — по id записи', async () => {
    await addColumn('entity')
    expect(mocks.focusRow).toHaveBeenCalledWith(mocks.column.mock.calls[0][0].id)
  })
})

describe('значения новой строки', () => {
  it('endpoint создаётся с первым методом из списка', async () => {
    await addDraftEndpoint('ctl')
    expect(mocks.endpoint.mock.calls[0][0]).toMatchObject({ controller_id: 'ctl', method: 'GET', draft: true })
  })
})
