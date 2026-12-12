import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ name: vi.fn(), create: vi.fn(), reload: vi.fn() }))
vi.mock('../../api/controller/attribute', () => ({ attribute: { name: mocks.name, create: mocks.create } }))
vi.mock('../state.svelte', () => ({ treeStore: { reload: mocks.reload, columnTypes: [], roots: [] } }))

import { addLinkColumn } from './create'

beforeEach(() => {
  vi.resetAllMocks()
  mocks.reload.mockResolvedValue(undefined)
})

describe('addLinkColumn', () => {
  it('создаёт FK-колонку с автоименем и отдаёт её id', async () => {
    mocks.name.mockResolvedValue({ name: 'tag_id' })
    mocks.create.mockResolvedValue({ errors: [] })
    const id = await addLinkColumn('link', 'tag')
    expect(mocks.create).toHaveBeenCalledWith(expect.objectContaining({ entity_id: 'link', id, name_db: 'tag_id', type: 'fk', fk_table: 'tag' }))
    expect(mocks.reload).toHaveBeenCalled()
  })

  it('имя не получено — колонка не создаётся, id нет', async () => {
    mocks.name.mockRejectedValue(new Error('no pk'))
    expect(await addLinkColumn('link', 'tag')).toBeNull()
    expect(mocks.create).not.toHaveBeenCalled()
  })
})
