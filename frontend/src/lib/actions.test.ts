import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  attrCreate: vi.fn(),
  epUpdate: vi.fn(),
  attrUpdate: vi.fn(),
  ctlUpdate: vi.fn(),
  entCreate: vi.fn(),
  epCreate: vi.fn(),
  ctlCreate: vi.fn(),
  svcCreate: vi.fn(),
}))

vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.get } }))
vi.mock('../api/controller/attribute', () => ({
  attribute: { create: mocks.attrCreate, update: mocks.attrUpdate, delete: vi.fn() },
}))
vi.mock('../api/controller/endpoint', () => ({
  endpoint: { create: mocks.epCreate, update: mocks.epUpdate, delete: vi.fn() },
}))
vi.mock('../api/controller/entity', () => ({
  entity: { create: mocks.entCreate, update: vi.fn(), delete: vi.fn() },
}))
vi.mock('../api/controller/service', () => ({
  service: { create: mocks.svcCreate, update: vi.fn(), delete: vi.fn() },
}))
vi.mock('../api/controller/controller', () => ({
  controller: { create: mocks.ctlCreate, update: mocks.ctlUpdate, delete: vi.fn() },
}))

import { buildTree, flatten, type TreeNode } from './tree'
import { renameNode, reportSaveError, saveForm, sectionCreates, serviceCreateAction, runCreate, submitCreate, type CreateAction } from './actions'
import { endpointCreate, menuGroups, menuItems } from './nodeActions'
import { createDialog } from './createDialog.svelte'
import { emptyValues, type CreateValues } from './createDialog'
import { HttpError } from '../api/http'
import { toasts } from './toasts.svelte'
import { treeStore } from './state.svelte'

const goService: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: true, has_docker: false, saved_name: '', migration: null,
  id: 'go', name: 'shop', template: 'go', has_entities: true, has_api: false, requests: [], responses: [],
  fixed: false,
  entities: [{ draft: false, errors: [], 
    id: 'ent', saved_name: '', name: 'product', m2m: false, link_columns: [], link_tables: [], relations: [],
    attributes: [{ ek_column: '', ek_service: '', ek_table: '', ek_type: '', id: 'col', saved_name: '', saved_type: '', name_db: 'column', type: 'text', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
      nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
    }],
  }],
  controllers: [],
}

const makerService: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'mk', name: 'maker-gui', template: 'maker', has_entities: false, has_api: true,
  requests: [{ id: 'file', saved_name: '', name: 'field_api', draft: false, errors: [], dtos: [{ source_id: null, draft: false, errors: [], id: 'dto', saved_name: '', name: 'FieldItem', fields: [] }] }],
  responses: [],
  fixed: true, entities: [],
  controllers: [{ draft: false, errors: [], 
    id: 'ctl', saved_name: '', name: 'field', path: '/api/field',
    endpoints: [{ retries: null, source_id: null, timeout_ms: null, 
      id: 'ep', saved_name: '', name: 'create', method: 'Post', path: '/create', full_path: '/api/field/create',
      draft: false, errors: [], request_id: null, response_id: null,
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
  mocks.ctlUpdate.mockResolvedValue({ errors: [], linked: null })
  mocks.entCreate.mockResolvedValue({})
  mocks.epUpdate.mockResolvedValue({ errors: [], linked: null })
  mocks.epCreate.mockResolvedValue({})
  mocks.ctlCreate.mockResolvedValue({})
  createDialog.request = null
  toasts.splice(0)
})

describe('serviceCreateAction («+ Сервис», №20)', () => {
  it('открывает окно сервиса с шаблонами дерева, без запроса к API', async () => {
    await treeStore.reload()
    await runCreate(serviceCreateAction())
    expect(createDialog.request).toEqual({ kind: 'service', templates: treeStore.templates })
    expect(mocks.svcCreate).not.toHaveBeenCalled()
  })
})

describe('menuItems', () => {
  it('корень «Services»: «+ Service» и «↻ Reload from disk», как на главной', () => {
    const root = buildTree(data)[0]
    expect(menuItems(root)).toEqual([
      expect.objectContaining({ text: 'Service', label: 'Add service', op: 'create', request: expect.objectContaining({ kind: 'service' }) }),
      expect.objectContaining({ text: '↻ Reload from disk', op: 'run', style: 'plain', page: null }),
    ])
  })

  it('раздел таблиц: только пункт «Добавить таблицу», связка — галочкой в окне создания', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    expect(menuItems(section)).toEqual([
      expect.objectContaining({ label: 'Add table', request: { kind: 'entity', anchor: section } }),
    ])
  })

  it('раздел контроллеров: пункт «Добавить контроллер» (TASK 16, FAQ 8)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    expect(menuItems(section)).toEqual([expect.objectContaining({ label: 'Add controller', request: { kind: 'controller', anchor: section } })])
  })

  it('раздел контроллеров: плюс «Добавить контроллер» (TASK 15, FAQ 13)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    expect(sectionCreates(section)[0]).toEqual(expect.objectContaining({ text: 'Controller', label: 'Add controller', request: { kind: 'controller', anchor: section } }))
  })

  it('endpoint — только «Переименовать» и «Удалить»: поля живут в Dto', () => {
    const groups = menuGroups(find(buildTree(data), 'create'))
    expect(groups.map((g) => g.items.map((i) => i.op))).toEqual([['rename', 'delete']])
  })

  it('контроллер: «+ Endpoint», затем переименование и удаление', () => {
    const ctl = find(buildTree(data), 'field')
    const groups = menuGroups(ctl)
    expect(groups[0].items.map((i) => i.text)).toEqual(['Endpoint'])
    expect(groups[1].items.map((i) => i.op)).toEqual(['rename', 'delete'])
  })

  it('контроллер — пункт «Добавить endpoint» через модалку (FAQ 9)', () => {
    const ctl = find(buildTree(data), 'field')
    expect(menuItems(ctl).filter((i) => i.op === 'create')).toEqual([expect.objectContaining({ request: { kind: 'endpoint', anchor: ctl } })])
  })

  it('файл — «+ Dto» через модалку, затем переименование и удаление', () => {
    const file = find(buildTree(data), 'field_api')
    expect(menuItems(file).filter((i) => i.op === 'create')).toEqual([expect.objectContaining({ label: 'Add Dto', request: { kind: 'dto', anchor: file } })])
    expect(menuItems(file).filter((i) => i.op !== 'create').map((i) => i.op)).toEqual(['rename', 'delete'])
  })

  it('раздел Request — «+ File» через модалку с якорем-разделом', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'dtoSection' && n.section === 'request')
    if (!section) throw new Error('нет раздела Request')
    expect(sectionCreates(section)).toEqual([expect.objectContaining({ label: 'Add file', request: { kind: 'file', anchor: section } })])
  })

  it('Dto — «+ Field» с источниками по методам endpoint, затем переименование и удаление', () => {
    const dto = find(buildTree(data), 'FieldItem')
    const creates = menuItems(dto).filter((i) => i.op === 'create')
    expect(creates).toEqual([expect.objectContaining({ label: 'Add field', request: expect.objectContaining({ kind: 'field', anchor: dto }) })])
    expect(menuItems(dto).filter((i) => i.op !== 'create').map((i) => i.op)).toEqual(['rename', 'delete'])
  })

  it('фиксированный сервис maker — меню пустое', () => {
    const maker = buildTree(data)[0].children[1]
    expect(menuItems(maker)).toEqual([])
  })


  it('таблица — в меню только переименовать и удалить, без добавления колонок', () => {
    const table = find(buildTree(data), 'product')
    const groups = menuGroups(table)
    expect(groups).toHaveLength(1)
    expect(groups[0].items.map((i) => i.op)).toEqual(['rename', 'delete'])
  })

  it('сервис с docker-compose.yaml: отдельная группа «Docker» с up, down и обновлением', () => {
    const tree = buildTree({ ...data, services: [{ ...goService, has_docker: true }] })
    const svc = tree[0].children[0]
    const docker = menuGroups(svc).find((g) => g.title === 'Docker')
    expect(docker?.items.map((i) => i.text)).toEqual(['docker compose up -d', 'docker compose down', '↻ Refresh'])
    expect(docker?.items.every((i) => i.op === 'run' && i.page === svc)).toBe(true)
  })

  it('сервис без docker-compose.yaml: группы «Docker» нет', () => {
    const svc = buildTree(data)[0].children[0]
    expect(menuGroups(svc).some((g) => g.title === 'Docker')).toBe(false)
  })
})

describe('кнопки создания на странице (FAQ 5, 13)', () => {
  it('контроллер — создание endpoint с якорем-контроллером, подпись «Endpoint»', () => {
    const ctl = find(buildTree(data), 'field')
    const create = endpointCreate(ctl)
    expect(create).toEqual(expect.objectContaining({ op: 'create', label: 'Add endpoint' }))
    expect(create?.request.kind).toBe('endpoint')
    expect(create?.request).toHaveProperty('anchor', ctl)
  })

  it('раздел таблиц — создание таблицы с якорем-разделом, подпись «Добавить таблицу»', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    const create = sectionCreates(section)[0]
    expect(create).toEqual(expect.objectContaining({ label: 'Add table' }))
    expect(create?.request.kind).toBe('entity')
    expect(create?.request).toHaveProperty('anchor', section)
  })

  it('узел без создания в разделе (таблица) — ничего', () => {
    expect(sectionCreates(find(buildTree(data), 'product'))).toEqual([])
  })
})

describe('окно создания (TASK 3, №5, №7)', () => {
  function section(kind: 'entities' | 'controllers'): TreeNode {
    const node = flatten(treeStore.roots).find((n) => n.kind === kind)
    if (!node) throw new Error(`нет раздела ${kind}`)
    return node
  }

  function values(change: Partial<CreateValues>): CreateValues {
    return { ...emptyValues(), ...change }
  }

  beforeEach(async () => {
    await treeStore.reload()
  })

  it('«Добавить контроллер» открывает окно с запросом controller и якорем-разделом, без запроса к API', async () => {
    const ctlData: TreeGet = { ...data, services: [{ ...goService, has_api: true, requests: [], responses: [] }] }
    const ctlSection = flatten(buildTree(ctlData)).find((n) => n.kind === 'controllers')
    if (!ctlSection) throw new Error('нет раздела контроллеров')
    const item = menuItems(ctlSection)[0] as CreateAction
    await runCreate(item)
    expect(createDialog.request).toEqual({ kind: 'controller', anchor: ctlSection })
    expect(mocks.ctlCreate).not.toHaveBeenCalled()
  })


  it('«Создать» endpoint: один запрос с введёнными полями, окно закрыто, выбран созданный endpoint', async () => {
    const ctl = find(treeStore.roots, 'field')
    createDialog.request = { kind: 'endpoint', anchor: ctl }
    mocks.epCreate.mockImplementation(async (body: { id: string }) => {
      const ep = { ...makerService.controllers[0].endpoints[0], id: body.id, name: 'list' }
      const ctlWithNew = { ...makerService.controllers[0], endpoints: [...makerService.controllers[0].endpoints, ep] }
      mocks.get.mockResolvedValue({ ...data, services: [goService, { ...makerService, controllers: [ctlWithNew] }] })
      return {}
    })
    await submitCreate({ kind: 'endpoint', anchor: ctl }, values({ name: 'list', method: 'POST', path: '/list' }))
    const body = mocks.epCreate.mock.calls[0][0]
    expect(body).toEqual({ controller_id: 'ctl', id: expect.any(String), name: 'list', method: 'POST', path: '/list', draft: false })
    expect(createDialog.request).toBeNull()
    expect(treeStore.selected?.key).toBe(`endpoint:${body.id}`)
    expect(treeStore.isExpanded(ctl)).toBe(true)
  })

  it('«Создать» сервис: запрос с именем и шаблоном, выбран созданный сервис', async () => {
    createDialog.request = { kind: 'service', templates: ['go'] }
    mocks.svcCreate.mockImplementation(async (body: { id: string }) => {
      mocks.get.mockResolvedValue({ ...data, services: [goService, { ...makerService, id: body.id, name: 'shop' }] })
      return {}
    })
    await submitCreate({ kind: 'service', templates: ['go'] }, values({ name: 'shop', template: 'go' }))
    const body = mocks.svcCreate.mock.calls[0][0]
    expect(body).toEqual({ id: expect.any(String), name: 'shop', template: 'go', draft: false })
    expect(createDialog.request).toBeNull()
    expect(treeStore.selected?.key).toBe(`service:${body.id}`)
  })

  it('«Создать» контроллер шлёт имя и путь', async () => {
    const ctlData: TreeGet = { ...data, services: [{ ...goService, has_api: true, requests: [], responses: [] }] }
    const ctlSection = flatten(buildTree(ctlData)).find((n) => n.kind === 'controllers')
    if (!ctlSection) throw new Error('нет раздела контроллеров')
    await submitCreate({ kind: 'controller', anchor: ctlSection }, values({ name: 'user', path: '/api/user' }))
    expect(mocks.ctlCreate).toHaveBeenCalledWith({ service_id: 'go', id: expect.any(String), name: 'user', path: '/api/user', draft: false })
  })

  it('таблица уходит с введённым именем, без таблиц связки', async () => {
    await submitCreate({ kind: 'entity', anchor: section('entities') }, values({ name: 'order' }))
    expect(mocks.entCreate).toHaveBeenCalledWith({ service_id: 'go', id: expect.any(String), name: 'order', link_tables: [], draft: false })
  })

  it('связка m2m — одним запросом с именем и двумя таблицами', async () => {
    await submitCreate({ kind: 'entity', anchor: section('entities') }, values({ name: 'pp', m2m: true, links: ['product', 'product'] }))
    expect(mocks.entCreate).toHaveBeenCalledWith(expect.objectContaining({ service_id: 'go', name: 'pp', link_tables: ['product', 'product'] }))
  })

  it('ошибка бэкенда (409): уходит вызывающему, окно открыто, тоста нет (№7)', async () => {
    const request = { kind: 'entity' as const, anchor: section('entities') }
    createDialog.request = request
    mocks.entCreate.mockRejectedValue(new HttpError('name taken', 409))
    await expect(submitCreate(request, values({ name: 'product' }))).rejects.toThrow('name taken')
    expect(createDialog.request).toBe(request)
    expect(toasts).toHaveLength(0)
  })
})

describe('renameNode', () => {
  it('переименование endpoint шлёт метод в верхнем регистре', async () => {
    const ep = find(buildTree(data), 'create')
    await renameNode(ep, 'make')
    expect(mocks.epUpdate).toHaveBeenCalledWith({ id: 'ep', name: 'make', method: 'POST', path: '/create', version: '', choices: [] })
  })

  it('переименование контроллера шлёт текущий path: правило FAQ 15 применяет бэкенд', async () => {
    const ctl = find(buildTree(data), 'field')
    await renameNode(ctl, 'form')
    expect(mocks.ctlUpdate).toHaveBeenCalledWith({ id: 'ctl', name: 'form', path: '/api/field', version: '', choices: [] })
  })
})

describe('подписи меню сервиса и раздела таблиц (FAQ 8, 15)', () => {
  it('меню сервиса без пунктов создания: только миграции, переименование, удаление', () => {
    const svc = buildTree(data)[0].children[0]
    expect(menuItems(svc).some((i) => i.op === 'create')).toBe(false)
    expect(menuItems(svc).map((i) => i.op)).toEqual(expect.arrayContaining(['rename', 'delete']))
  })

  it('раздел таблиц: пункт «Добавить таблицу» (FAQ 8)', () => {
    const section = flatten(buildTree(data)).find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    expect(menuItems(section)[0]).toEqual(expect.objectContaining({ label: 'Add table', request: { kind: 'entity', anchor: section } }))
  })

  it('контроллер: пункт «Добавить endpoint»', () => {
    const ctl = find(buildTree(data), 'field')
    expect(menuItems(ctl)).toEqual(expect.arrayContaining([expect.objectContaining({ label: 'Add endpoint', request: { kind: 'endpoint', anchor: ctl } })]))
  })
})

describe('создание связки (FAQ 28)', () => {
  it('в разделе таблиц нет отдельного пункта связки', () => {
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [{ draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null, id: 'go', name: 'shop', template: 'go', has_entities: true, has_api: false, requests: [], responses: [], fixed: false, controllers: [], entities: [] } as unknown as TreeService] }))
      .find((n) => n.kind === 'entities')
    if (!section) throw new Error('нет раздела таблиц')
    expect(sectionCreates(section)).toEqual([expect.objectContaining({ request: { kind: 'entity', anchor: section } })])
  })
})

describe('reportSaveError (№26): перезагрузка дерева по errors, не по 409', () => {
  it('400 с errors перезагружает дерево', async () => {
    mocks.get.mockClear()

    reportSaveError(new HttpError('required', 400, [{ name: 'name', message: 'required' }]))

    await vi.waitFor(() => expect(mocks.get).toHaveBeenCalled())
  })

  it('400 без errors дерево не перезагружает', async () => {
    mocks.get.mockClear()

    reportSaveError(new HttpError('bad', 400, []))

    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(mocks.get).not.toHaveBeenCalled()
  })
})

describe('модалка создания и ошибки полей (FAQ 11, 25, Р8)', () => {
  it('сохранение с ошибкой без поля (200 errors) показывает тост, с полем — только под полем', async () => {
    await saveForm(() => Promise.resolve({ errors: [{ name: '', message: 'changed on disk' }] }))
    expect(toasts.map((t) => t.text)).toContain('changed on disk')
    toasts.splice(0)
    await saveForm(() => Promise.resolve({ errors: [{ name: 'name', message: 'занято' }] }))
    expect(toasts).toHaveLength(0)
  })

  it('400 с полем name: модалка не закрывается, ошибка уходит с ответом (FAQ 11)', async () => {
    const ctl = find(treeStore.roots, 'field')
    createDialog.request = { kind: 'endpoint', anchor: ctl }
    mocks.epCreate.mockRejectedValue(new HttpError('bad', 400, [{ name: 'name', message: 'required' }]))
    await expect(submitCreate({ kind: 'endpoint', anchor: ctl }, { ...emptyValues(), name: '', method: 'POST' })).rejects.toMatchObject({
      errors: [{ name: 'name', message: 'required' }],
    })
    expect(createDialog.request).not.toBeNull()
  })

  it('Р8: переименование с ошибкой поля — тост первым сообщением и переход на узел', async () => {
    const ep = find(buildTree(data), 'create')
    mocks.epUpdate.mockResolvedValue({ errors: [{ name: 'name', message: 'занято' }], linked: null })
    await renameNode(ep, 'make')
    expect(toasts.map((t) => t.text)).toContain('занято')
    expect(treeStore.selected?.key).toBe(ep.key)
  })

  it('меню файла создаёт Dto, меню Dto создаёт поле через модалку', () => {
    const file = find(treeStore.roots, 'field_api')
    expect(menuItems(file).find((i) => i.op === 'create' && i.request.kind === 'dto')).toBeDefined()
    const dto = find(treeStore.roots, 'FieldItem')
    expect(menuItems(dto).find((i) => i.op === 'create' && i.request.kind === 'field')).toBeDefined()
  })
})
