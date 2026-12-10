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
import { confirmM2m, createM2m, m2mCreateAction, menuItems, panelCreate, renameNode, runCreate, serviceMenuItems, type MenuItem } from './actions'
import { linkTableOptions, m2mDialog } from './m2mDialog.svelte'
import { endpoint } from '../api/controller/endpoint'

const goService: TreeService = { default_name: false, has_migrations: true, migration: null,
  id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
  has_fields: false, fixed: false,
  entities: [{ default_name: false,
    id: 'ent', name: 'product', m2m: false, relations: [],
    attributes: [{ default_name: false,
      id: 'col', name_db: 'column', type: 'text', length: 0, error: '', default: '', fk_table: '', fk_column: '', fk_type: '',
      nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, missing: [],
    }],
  }],
  controllers: [],
}

const makerService: TreeService = { default_name: false, has_migrations: false, migration: null,
  id: 'mk', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
  has_fields: true, fixed: true, entities: [],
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

describe('serviceMenuItems (кнопка «+ Сервис», FAQ 3, 15)', () => {
  it('один шаблон — всё равно один пункт создания сервиса', () => {
    expect(serviceMenuItems(['go'])).toEqual([{ label: 'Добавить сервис: go', op: 'createService', template: 'go' }])
  })

  it('по пункту на каждый шаблон', () => {
    expect(serviceMenuItems(['go', 'other']).map((i) => i.op)).toEqual(['createService', 'createService'])
  })

  it('без шаблонов пунктов нет', () => {
    expect(serviceMenuItems([])).toEqual([])
  })
})

describe('menuItems', () => {
  it('раздел таблиц: пункт «Добавить таблицу m2m» создаёт таблицу-связку (FAQ 56)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    expect(menuItems(section)).toEqual([
      expect.objectContaining({ label: 'Добавить таблицу', kind: 'entity' }),
      expect.objectContaining({ label: 'Добавить таблицу m2m', op: 'create', kind: 'entity', m2m: true }),
    ])
  })

  it('раздел контроллеров: пункт «Добавить контроллер» (TASK 16, FAQ 8)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    expect(menuItems(section)).toEqual([expect.objectContaining({ label: 'Добавить контроллер', kind: 'controller' })])
  })

  it('раздел контроллеров: плюс «Добавить контроллер» (TASK 15, FAQ 13)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    expect(panelCreate(section)).toEqual(expect.objectContaining({ label: 'Добавить контроллер', kind: 'controller' }))
  })

  it('endpoint — только «Переименовать» и «Удалить» (FAQ 9)', () => {
    const ep = find(buildTree(data), 'create')
    expect(menuItems(ep).map((i) => i.op)).toEqual(['rename', 'delete'])
  })

  it('контроллер — пункт «Добавить endpoint» и только он (FAQ 9)', () => {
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

describe('panelCreate (правая панель, FAQ 5, 13)', () => {
  it('контроллер — создание endpoint с якорем-контроллером, подпись «Endpoint»', () => {
    const ctl = find(buildTree(data), 'field')
    const create = panelCreate(ctl)
    expect(create).toEqual(expect.objectContaining({ op: 'create', kind: 'endpoint', label: 'Добавить endpoint' }))
    expect(create?.anchor).toBe(ctl)
  })

  it('раздел таблиц — создание таблицы с якорем-разделом, подпись «Добавить таблицу»', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    const create = panelCreate(section)
    expect(create).toEqual(expect.objectContaining({ kind: 'entity', label: 'Добавить таблицу' }))
    expect(create?.anchor).toBe(section)
  })

  it('узел без создания в панели (таблица) — ничего', () => {
    expect(panelCreate(find(buildTree(data), 'product'))).toBeNull()
  })
})

describe('создание без имени (FAQ 4)', () => {
  it('таблица уходит с пустым именем — подбор имени делает бэкенд', async () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    await runCreate({ label: 'Добавить таблицу', op: 'create', kind: 'entity', anchor: section })
    expect(mocks.entCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', name: '', link_tables: [] }))
  })
})

describe('создание связки m2m (FAQ 57)', () => {
  function section(): TreeNode {
    const node = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!node) throw new Error('нет раздела таблиц')
    return node
  }

  it('«many-to-many» открывает выбор таблиц и ничего не создаёт', async () => {
    m2mDialog.anchor = null
    await runCreate(m2mCreateAction(section()))
    expect((m2mDialog.anchor as TreeNode | null)?.kind).toBe('entities')
    expect(mocks.entCreate).not.toHaveBeenCalled()
    m2mDialog.anchor = null
  })

  it('связка создаётся одним запросом с двумя таблицами, имя подбирает бэкенд', async () => {
    await createM2m(section(), ['product', 'product'])
    expect(mocks.entCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', name: '', link_tables: ['product', 'product'] }))
  })

  it('«Создать» закрывает диалог и создаёт связку в разделе, который был в диалоге (не пустой сервис → 405)', async () => {
    m2mDialog.anchor = section()
    await confirmM2m(['product', 'product'])
    expect(m2mDialog.anchor).toBeNull()
    expect(mocks.entCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', link_tables: ['product', 'product'] }))
  })

  it('в выборе — записанные таблицы раздела', () => {
    expect(linkTableOptions(section())).toEqual(['product'])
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

describe('подписи меню сервиса и раздела таблиц (FAQ 8, 15)', () => {
  it('меню сервиса без пунктов создания: только миграции, переименование, удаление', () => {
    const svc = buildTree(data)[0]
    expect(menuItems(svc).some((i) => i.op === 'create')).toBe(false)
    expect(menuItems(svc).map((i) => i.op)).toEqual(expect.arrayContaining(['rename', 'delete']))
  })

  it('раздел таблиц: пункт «Добавить таблицу» (FAQ 8)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    expect(menuItems(section)[0]).toEqual(expect.objectContaining({ label: 'Добавить таблицу', kind: 'entity' }))
  })

  it('контроллер: пункт «Добавить endpoint»', () => {
    const ctl = find(buildTree(data), 'field')
    expect(menuItems(ctl)).toEqual(expect.arrayContaining([expect.objectContaining({ label: 'Добавить endpoint', kind: 'endpoint' })]))
  })
})

describe('m2mCreateAction (FAQ 28)', () => {
  it('«many-to-many» в разделе таблиц — пункт создания связки (m2m: true)', () => {
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [{ default_name: false, has_migrations: false, migration: null, id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false, has_fields: false, fixed: false, controllers: [], entities: [] } as unknown as TreeService] }))
      .find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    expect(m2mCreateAction(section)).toMatchObject({ op: 'create', kind: 'entity', m2m: true, anchor: section })
  })
})
