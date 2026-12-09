import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  attrCreate: vi.fn(),
  epUpdate: vi.fn(),
  attrUpdate: vi.fn(),
  ctlUpdate: vi.fn(),
}))

vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.get } }))
vi.mock('../api/controller/attribute', () => ({
  attribute: { create: mocks.attrCreate, update: mocks.attrUpdate, delete: vi.fn() },
}))
vi.mock('../api/controller/endpoint', () => ({
  endpoint: { create: vi.fn(), update: mocks.epUpdate, delete: vi.fn() },
}))
vi.mock('../api/controller/controller', () => ({
  controller: { create: vi.fn(), update: mocks.ctlUpdate, delete: vi.fn() },
}))

import { buildTree, flatten, type TreeNode } from './tree'
import { menuItems, renameNode, runCreate } from './actions'
import { endpoint } from '../api/controller/endpoint'

const goService: TreeService = {
  id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
  has_fields: false, route_paths: false, shared_types: false, fixed: false,
  entities: [{
    id: 'ent', name: 'product',
    attributes: [{
      id: 'col', name_db: 'column', type_db: 'text', default: '', fk_table: '', fk_type: '',
      nullable: false, primary_key: false, draft: false, missing: [],
    }],
  }],
  controllers: [],
}

const makerService: TreeService = {
  id: 'mk', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
  has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [],
  controllers: [{
    id: 'ctl', name: 'field', path: '/api/field', dtos: [],
    endpoints: [{
      id: 'ep', name: 'create', method: 'Post', path: '/create', full_path: '/api/field/create',
      draft: false, missing: [], request: [], response: [],
    }],
  }],
}

const data: TreeGet = { templates: ['go'], services: [goService, makerService] }

function find(roots: TreeNode[], name: string): TreeNode {
  const hit = flatten(roots).find((n) => n.name === name)
  if (!hit) throw new Error(`нет узла ${name}`)
  return hit
}

beforeEach(() => {
  vi.clearAllMocks()
  mocks.get.mockResolvedValue(data)
  mocks.attrCreate.mockResolvedValue({})
  mocks.attrUpdate.mockResolvedValue({})
  mocks.ctlUpdate.mockResolvedValue({})
  mocks.epUpdate.mockResolvedValue({})
})

describe('menuItems', () => {
  it('раздел Request — только «Создать»', () => {
    const roots = buildTree(data)
    const request = find(roots, 'create').children[0]
    expect(request.kind).toBe('request')
    const items = menuItems(request, [])
    expect(items).toHaveLength(1)
    expect(items[0]).toMatchObject({ op: 'create', kind: 'field', label: 'Создать' })
  })

  it('фиксированный сервис maker — меню пустое', () => {
    const maker = buildTree(data)[1]
    expect(menuItems(maker, ['go'])).toEqual([])
  })

  it('пустое место дерева — создание сервиса по каждому шаблону', () => {
    expect(menuItems(null, ['go', 'other'])).toEqual([
      { label: 'Создать сервис: go', op: 'createService', template: 'go' },
      { label: 'Создать сервис: other', op: 'createService', template: 'other' },
    ])
  })

  it('path-поле запроса — только «Создать»: имя и удаление следуют за путём endpoint', () => {
    const field = (id: string, name: string, source: string) => ({
      id, name, type: 'uuid', array: false, optional: false, source, draft: false, missing: [], error: '',
    })
    const ctl = makerService.controllers[0]
    const svc: TreeService = {
      ...makerService,
      controllers: [{ ...ctl, endpoints: [{ ...ctl.endpoints[0], request: [field('p', 'id', 'path'), field('b', 'name', 'body')] }] }],
    }
    const roots = buildTree({ templates: [], services: [svc] })
    expect(menuItems(find(roots, 'id'), []).map((i) => i.op)).toEqual(['create'])
    expect(menuItems(find(roots, 'name'), []).map((i) => i.op)).toEqual(['create', 'rename', 'delete'])
  })

  it('таблица — создать колонку, переименовать, удалить', () => {
    const table = find(buildTree(data), 'product')
    expect(menuItems(table, []).map((i) => i.op)).toEqual(['create', 'rename', 'delete'])
  })
})

describe('runItem create', () => {
  it('создание колонки при занятом column шлёт attribute.create с column_1', async () => {
    const table = find(buildTree(data), 'product')
    const item = menuItems(table, []).find((i) => i.op === 'create')
    if (!item) throw new Error('нет пункта создания')

    await runCreate(item)

    expect(mocks.attrCreate).toHaveBeenCalledTimes(1)
    expect(mocks.attrCreate).toHaveBeenCalledWith(
      expect.objectContaining({ entity_id: 'ent', name_db: 'column_1', id: expect.any(String) }),
    )
  })
})

describe('renameNode', () => {
  it('переименование endpoint шлёт метод в верхнем регистре', async () => {
    const ep = find(buildTree(data), 'create')
    await renameNode(ep, 'make')
    expect(mocks.epUpdate).toHaveBeenCalledWith({ id: 'ep', name: 'make', method: 'POST', path: '/create' })
  })

  it('переименование контроллера шлёт текущий path: правило FAQ 15 применяет бэкенд', async () => {
    const ctl = find(buildTree(data), 'field')
    await renameNode(ctl, 'form')
    expect(mocks.ctlUpdate).toHaveBeenCalledWith({ id: 'ctl', name: 'form', path: '/api/field' })
  })
})
