import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  attrCreate: vi.fn(),
  epUpdate: vi.fn(),
  attrUpdate: vi.fn(),
  ctlUpdate: vi.fn(),
  entCreate: vi.fn(),
}))

vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.get } }))
vi.mock('../api/controller/attribute', () => ({
  attribute: { create: mocks.attrCreate, update: mocks.attrUpdate, delete: vi.fn() },
}))
vi.mock('../api/controller/endpoint', () => ({
  endpoint: { create: vi.fn(), update: mocks.epUpdate, delete: vi.fn() },
}))
vi.mock('../api/controller/entity', () => ({
  entity: { create: mocks.entCreate, update: vi.fn(), delete: vi.fn() },
}))
vi.mock('../api/controller/controller', () => ({
  controller: { create: vi.fn(), update: mocks.ctlUpdate, delete: vi.fn() },
}))

import { buildTree, flatten, type TreeNode } from './tree'
import { menuItems, panelItems, renameNode, runCreate, serviceMenuItems, type MenuItem } from './actions'
import { endpoint } from '../api/controller/endpoint'

const goService: TreeService = { default_name: false, has_migrations: true, migration: null,
  id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
  has_fields: false, route_paths: false, shared_types: false, fixed: false,
  entities: [{ default_name: false,
    id: 'ent', name: 'product',
    attributes: [{ default_name: false,
      id: 'col', name_db: 'column', type: 'text', length: 0, error: '', default: '', fk_table: '', fk_type: '',
      nullable: false, primary_key: false, draft: false, missing: [],
    }],
  }],
  controllers: [],
}

const makerService: TreeService = { default_name: false, has_migrations: false, migration: null,
  id: 'mk', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
  has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [],
  controllers: [{ default_name: false,
    id: 'ctl', name: 'field', path: '/api/field', dtos: [{ default_name: false, id: 'dto', name: 'FieldItem', fields: [] }],
    endpoints: [{ default_name: false,
      id: 'ep', name: 'create', method: 'Post', path: '/create', full_path: '/api/field/create',
      draft: false, missing: [], request: [], response: [],
    }],
  }],
}

const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [goService, makerService] }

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
  mocks.entCreate.mockResolvedValue({})
  mocks.epUpdate.mockResolvedValue({})
})

describe('serviceMenuItems (кнопка «+ Сервис», FAQ 3)', () => {
  it('один шаблон — всё равно один пункт создания сервиса', () => {
    expect(serviceMenuItems(['go'])).toEqual([{ label: 'Создать сервис: go', op: 'createService', template: 'go' }])
  })

  it('по пункту на каждый шаблон', () => {
    expect(serviceMenuItems(['go', 'other']).map((i) => i.op)).toEqual(['createService', 'createService'])
  })

  it('без шаблонов пунктов нет', () => {
    expect(serviceMenuItems([])).toEqual([])
  })
})

describe('menuItems', () => {
  it('раздел групп контроллеров: пункт «Создать группу контроллеров» (TASK 16)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    expect(menuItems(section)).toEqual([expect.objectContaining({ label: 'Создать группу контроллеров', kind: 'controller' })])
  })

  it('раздел групп контроллеров: кнопка «+ Группа контроллеров» (TASK 15)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    expect(panelItems(section)[0]).toEqual(expect.objectContaining({ label: '+ Группа контроллеров', kind: 'controller' }))
  })

  it('endpoint — только «Переименовать» и «Удалить» (FAQ 9)', () => {
    const ep = find(buildTree(data), 'create')
    expect(menuItems(ep).map((i) => i.op)).toEqual(['rename', 'delete'])
  })

  it('контроллер — пункт «Создать» только endpoint (FAQ 9)', () => {
    const ctl = find(buildTree(data), 'field')
    const creates = menuItems(ctl).filter((i) => i.op === 'create')
    expect(creates).toEqual([expect.objectContaining({ kind: 'endpoint' })])
  })

  it('фиксированный сервис maker — меню пустое', () => {
    const maker = buildTree(data)[1]
    expect(menuItems(maker)).toEqual([])
  })


  it('таблица — переименовать и удалить; колонки создаются в панели таблицы', () => {
    const table = find(buildTree(data), 'product')
    expect(menuItems(table).map((i) => i.op)).toEqual(['rename', 'delete'])
  })
})

describe('panelItems (правая панель, FAQ 11)', () => {
  it('контроллер — create endpoint с якорем-контроллером и delete для каждого endpoint', () => {
    const ctl = find(buildTree(data), 'field')
    const items = panelItems(ctl)
    const create = items.find((i): i is Extract<MenuItem, { op: 'create' }> => i.op === 'create')
    expect(create).toEqual(expect.objectContaining({ kind: 'endpoint' }))
    expect(create?.anchor).toBe(ctl)
    expect(items.filter((i) => i.op === 'delete').map((i) => i.node.name)).toEqual(['create'])
  })

  it('раздел таблиц — create table с якорем-разделом и delete для каждой таблицы', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    const items = panelItems(section)
    const create = items.find((i): i is Extract<MenuItem, { op: 'create' }> => i.op === 'create')
    expect(create).toEqual(expect.objectContaining({ kind: 'entity', label: '+ Таблица' }))
    expect(create?.anchor).toBe(section)
    expect(items.filter((i) => i.op === 'delete').map((i) => i.node.name)).toEqual(['product'])
  })
})

describe('создание без имени (FAQ 4)', () => {
  it('таблица уходит с пустым именем — подбор имени делает бэкенд', async () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    await runCreate({ label: '+ Таблица', op: 'create', kind: 'entity', anchor: section })
    expect(mocks.entCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', name: '' }))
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
