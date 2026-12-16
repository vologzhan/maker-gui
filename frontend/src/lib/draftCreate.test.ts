import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeService } from '../api/response/tree'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  svcCreate: vi.fn(),
  ctlCreate: vi.fn(),
  entCreate: vi.fn(),
  epCreate: vi.fn(),
}))

vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.get } }))
vi.mock('../api/controller/service', () => ({ service: { create: mocks.svcCreate, update: vi.fn(), delete: vi.fn() } }))
vi.mock('../api/controller/controller', () => ({ controller: { create: mocks.ctlCreate, update: vi.fn(), delete: vi.fn() } }))
vi.mock('../api/controller/entity', () => ({ entity: { create: mocks.entCreate, update: vi.fn(), delete: vi.fn() } }))
vi.mock('../api/controller/endpoint', () => ({ endpoint: { create: mocks.epCreate, update: vi.fn(), delete: vi.fn() } }))

import { buildTree, flatten, type TreeNode } from './tree'
import { runAction } from './actions'
import { endpointDraftAction, sectionDraftCreates, serviceDraftAction } from './nodeActions'
import { createDialog } from './createDialog.svelte'

const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'go', name: 'shop', template: 'go', has_entities: true, has_api: true, requests: [], responses: [],
  fixed: false, entities: [], controllers: [],
}

function section(kind: string): TreeNode {
  const found = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === kind)
  if (!found) throw new Error(`нет раздела ${kind}`)
  return found
}

beforeEach(() => {
  vi.clearAllMocks()
  mocks.get.mockResolvedValue({ templates: [], field_types: [], column_types: [], services: [] })
})

describe('кнопки «Add …» под списками создают черновик без модалки', () => {
  it('controller: create с draft и пустым именем, модалка не открывается', async () => {
    const [action] = sectionDraftCreates(section('controllers'))
    expect(action.op).toBe('run')
    await runAction(action)
    expect(mocks.ctlCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', name: '', draft: true }))
    expect(createDialog.request).toBeNull()
  })

  it('entity: create с draft', async () => {
    const [action] = sectionDraftCreates(section('entities'))
    await runAction(action)
    expect(mocks.entCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', name: '', draft: true }))
  })

  it('service на главной: create с draft', async () => {
    await runAction(serviceDraftAction())
    expect(mocks.svcCreate).toHaveBeenCalledWith(expect.objectContaining({ name: '', draft: true }))
    expect(createDialog.request).toBeNull()
  })

  it('endpoint под списком контроллера: create с draft', async () => {
    const ctl = { ...section('controllers'), id: 'ctl' }
    await runAction(endpointDraftAction(ctl))
    expect(mocks.epCreate).toHaveBeenCalledWith(expect.objectContaining({ controller_id: 'ctl', name: '', draft: true }))
  })
})
