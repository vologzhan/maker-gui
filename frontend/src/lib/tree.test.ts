import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeClient, TreeDto, TreeDtoFile, TreeEndpoint, TreeEntity, TreeField, TreeGet, TreeService } from '../api/response/tree'
import {
  buildTree,
  dtoUsages,
  endpointUsages,
  flatten,
  hashFromPath,
  pathFromHash,
  resolveLegacyPath,
  resolveSelection,
  tableUsages,
  type TreeNode,
  usageLabel,
} from './tree'

function field(id: string, name: string, draft = false, dtoId: string | null = null): TreeField {
  return { source_id: null, id, saved_name: '', name, type: 'string', array: false, optional: false, header: '', draft, errors: draft ? [{ confirm: false, name: 'type', message: 'required' }] : [],
    from_path: false, from_header: false, from_body: true, from_query: false, dto_id: dtoId }
}

function attribute(id: string, name: string): TreeAttribute {
  return { ek_column: '', ek_service: '', ek_table: '', ek_type: '', id, saved_name: '', saved_type: '', name_db: name, type: 'text', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
  }
}

function dto(id: string, name: string, fields: TreeField[] = []): TreeDto {
  return { source_id: null, id, saved_name: '', name, fields, draft: false, errors: [] }
}

function file(id: string, name: string, dtos: TreeDto[]): TreeDtoFile {
  return { id, saved_name: '', name, dtos, draft: false, errors: [] }
}

function endpoint(id: string, name: string, requestId: string | null = null, responseId: string | null = null, method = 'Post'): TreeEndpoint {
  return { retries: null, source_id: null, timeout_ms: null, id, saved_name: '', name, method, path: '/x', full_path: '/api/x/x', draft: false, errors: [], request_id: requestId, response_id: responseId }
}

const goService: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: true, has_docker: false, saved_name: '', migration: null,
  id: 'go-id',
  name: 'shop',
  template: 'go',
  has_entities: true,
  has_api: false,
  fixed: false,
  entities: [{ draft: false, errors: [], id: 'ent', saved_name: '', name: 'product', attributes: [attribute('col', 'title')], m2m: false, link_columns: [], link_tables: [], relations: [] }],
  controllers: [],
  requests: [],
  responses: [],
}

const makerService: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'maker-id',
  name: 'maker-gui',
  template: 'maker',
  has_entities: false,
  has_api: true,
  fixed: true,
  entities: [],
  controllers: [
    { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'field', path: '/api/field',
      endpoints: [endpoint('ep', 'create', 'req', 'res', 'GET')],
    },
  ],
  requests: [file('fr', 'field', [dto('req', 'FieldCreate', [field('f1', 'name'), field('f2', 'kind', true), field('f3', 'owner', false, 'res')])])],
  responses: [file('fs', 'field', [dto('res', 'FieldItem', [field('d1', 'value')])])],
}

const data: TreeGet = { templates: ['go', 'maker'], field_types: [], column_types: [], services: [goService, makerService] }

function byPath(roots: TreeNode[], ...path: string[]): TreeNode {
  const hit = flatten(roots).find((n) => n.path.join('/') === path.join('/'))
  if (!hit) throw new Error(`нет узла ${path.join('/')}`)
  return hit
}

describe('buildTree', () => {
  it('единственный корень «Services» с пустым путём, сервисы — его дети', () => {
    const roots = buildTree(data)
    expect(roots).toHaveLength(1)
    expect(roots[0]).toEqual(expect.objectContaining({ kind: 'services', name: 'Services', path: [], parent: null }))
    expect(roots[0].children.map((c) => c.name)).toEqual(['shop', 'maker-gui'])
    expect(roots[0].children[0].path).toEqual(['shop'])
  })

  it('сервис без API получает только «Tables»; у сервиса с API есть раздел API', () => {
    const [shop, maker] = buildTree(data)[0].children
    expect(shop.children.map((c) => c.kind)).toEqual(['entities'])
    expect(maker.children.map((c) => c.kind)).toEqual(['api'])
  })

  it('раздел API содержит Controller, Request и Response', () => {
    const api = byPath(buildTree(data), 'maker-gui', 'api')
    expect(api.name).toBe('API')
    expect(api.children.map((c) => c.name)).toEqual(['Controllers', 'Requests', 'Responses'])
    expect(api.children.map((c) => c.kind)).toEqual(['controllers', 'dtoSection', 'dtoSection'])
    expect(api.children.map((c) => c.section)).toEqual([null, 'request', 'response'])
  })

  it('пути узлов уникальны, у Request и Response разные сегменты', () => {
    const paths = flatten(buildTree(data)).map((n) => n.path.join('/'))
    expect(new Set(paths).size).toBe(paths.length)
    expect(byPath(buildTree(data), 'maker-gui', 'api', 'requests')).toBeDefined()
    expect(byPath(buildTree(data), 'maker-gui', 'api', 'responses')).toBeDefined()
  })

  it('файл — узел раздела с Dto внутри, Dto получает секцию файла', () => {
    const roots = buildTree(data)
    const dtoNode = byPath(roots, 'maker-gui', 'api', 'requests', 'field', 'FieldCreate')
    expect(dtoNode.kind).toBe('dto')
    expect(dtoNode.section).toBe('request')
    expect(byPath(roots, 'maker-gui', 'api', 'responses', 'field', 'FieldItem').section).toBe('response')
  })

  it('колонки не строятся в дереве: таблица — листовой узел', () => {
    const table = byPath(buildTree(data), 'shop', 'entities', 'product')
    expect(table.kind).toBe('entity')
    expect(table.children).toEqual([])
    expect(flatten(buildTree(data)).map((n) => n.kind)).not.toContain('attribute')
  })

  it('endpoint — листовой узел: поля Request и Response не строятся', () => {
    const ep = byPath(buildTree(data), 'maker-gui', 'api', 'controllers', 'field', 'create')
    expect(ep.kind).toBe('endpoint')
    expect(ep.children).toEqual([])
  })

  it('у черновика endpoint тоже нет детей', () => {
    const draft: TreeEndpoint = { ...endpoint('ep-draft', 'archive'), draft: true, errors: [{ confirm: false, name: 'method', message: 'required' }] }
    const svc: TreeService = { ...makerService, controllers: [{ ...makerService.controllers[0], endpoints: [draft] }] }
    const ep = byPath(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] }), 'maker-gui', 'api', 'controllers', 'field', 'archive')
    expect(ep.draft).toBe(true)
    expect(ep.children).toEqual([])
  })

  it('draft и errors узла дерева берутся из данных всех видов', () => {
    const errors = [{ name: 'name', confirm: false, message: 'required' }]
    const svc: TreeService = {
      ...makerService,
      draft: true,
      errors,
      requests: [{ ...makerService.requests[0], draft: true, errors }],
    }
    const roots = buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })
    const service = byPath(roots, 'maker-gui')
    expect(service.draft).toBe(true)
    expect(service.errors).toEqual(errors)
    const dtoFileNode = byPath(roots, 'maker-gui', 'api', 'requests', 'field')
    expect(dtoFileNode.draft).toBe(true)
    expect(dtoFileNode.errors).toEqual(errors)
  })

  it('меню: фиксированный сервис без меню, сервис — меню сервиса, разделы — раздел, элементы — элемент', () => {
    const roots = buildTree(data)[0].children
    expect(roots[1].menu).toBe('none')
    expect(roots[0].menu).toBe('service')
    expect(byPath(roots, 'shop', 'entities').menu).toBe('section')
    expect(byPath(roots, 'shop', 'entities', 'product').menu).toBe('item')
    expect(byPath(roots, 'maker-gui', 'api', 'requests', 'field').menu).toBe('item')
  })

  it('ключ узла — тип и id; у Request и Response ключи разные', () => {
    const roots = buildTree(data)
    expect(byPath(roots, 'maker-gui', 'api', 'controllers', 'field', 'create').key).toBe('endpoint:ep')
    const keys = flatten(roots).map((n) => n.key)
    expect(new Set(keys).size).toBe(keys.length)
  })
})

describe('Clients (№15, 18)', () => {
  const client = (id: string, name: string): TreeClient => ({ id, name, saved_name: name, source: 'maker-gui', source_id: 'src', url: '', timeout_ms: 10000, retries: 0,
    endpoints: [], requests: [], responses: [], stale: [], draft: false, errors: [] })
  const withClients = (has: boolean): TreeGet => ({ ...data, services: [{ ...goService, has_clients: has, clients: has ? [client('cl', 'maker')] : [] }] })

  it('раздел Clients идёт после таблиц и содержит клиентов', () => {
    const [shop] = buildTree(withClients(true))[0].children
    expect(shop.children.map((c) => c.kind)).toEqual(['entities', 'clients'])
    const section = shop.children[1]
    expect(section.children.map((c) => [c.kind, c.name])).toEqual([['client', 'maker']])
  })

  it('без has_clients раздела нет', () => {
    const [shop] = buildTree(withClients(false))[0].children
    expect(shop.children.map((c) => c.kind)).toEqual(['entities'])
  })
})

describe('старые адреса (FAQ 12)', () => {
  const svc = ['maker-gui', 'controllers', 'item']

  it('адрес endpoint и его полей ведёт на новый узел endpoint', () => {
    const roots = buildTree(data)
    const old = resolveLegacyPath(['maker-gui', 'controllers', 'field', 'create', 'request', 'name'])
    expect(resolveSelection(roots, { key: null, path: old })?.key).toBe('endpoint:ep')
    expect(resolveLegacyPath(['maker-gui', 'controllers', 'field', 'create', 'response'])).toEqual(['maker-gui', 'api', 'controllers', 'field', 'create'])
  })

  it('адрес раздела «controllers» ведёт в раздел API', () => {
    expect(resolveLegacyPath(['maker-gui', 'controllers'])).toEqual(['maker-gui', 'api', 'controllers'])
  })

  it('путь старого DTO контроллера и его поля — к контроллеру', () => {
    expect(resolveLegacyPath([...svc, 'dtos', 'tag'])).toEqual(['maker-gui', 'api', 'controllers', 'item'])
    expect(resolveLegacyPath([...svc, 'dtos', 'tag', 'value'])).toEqual(['maker-gui', 'api', 'controllers', 'item'])
  })

  it('endpoint с именем request не меняется; таблицы и новые адреса без изменений', () => {
    expect(resolveLegacyPath([...svc, 'request'])).toEqual(['maker-gui', 'api', 'controllers', 'item', 'request'])
    expect(resolveLegacyPath(['shop', 'entities', 'product', 'title'])).toEqual(['shop', 'entities', 'product'])
    expect(resolveLegacyPath(['maker-gui', 'api', 'requests', 'field', 'FieldCreate'])).toEqual(['maker-gui', 'api', 'requests', 'field', 'FieldCreate'])
  })
})

describe('resolveSelection', () => {
  it('находит узел по ключу', () => {
    const roots = buildTree(data)
    expect(resolveSelection(roots, { key: 'endpoint:ep', path: [] })?.name).toBe('create')
  })

  it('если id сменились, находит по пути из имён', () => {
    const renamed: TreeGet = {
      ...data,
      services: [goService, { ...makerService, controllers: [{ ...makerService.controllers[0], id: 'new-ctl', endpoints: [endpoint('new-ep', 'create')] }] }],
    }
    const hit = resolveSelection(buildTree(renamed), {
      key: 'endpoint:ep',
      path: ['maker-gui', 'api', 'controllers', 'field', 'create'],
    })
    expect(hit?.id).toBe('new-ep')
  })

  it('узла больше нет — ближайший существующий раздел выше', () => {
    const roots = buildTree(data)
    expect(resolveSelection(roots, { key: 'entity:gone', path: ['shop', 'entities', 'gone'] })?.kind).toBe('entities')
    expect(resolveSelection(roots, { key: 'controller:gone', path: ['maker-gui', 'api', 'controllers', 'gone'] })?.kind).toBe('controllers')
    expect(resolveSelection(roots, { key: 'dto:gone', path: ['maker-gui', 'api', 'requests', 'field', 'gone'] })?.kind).toBe('dtoFile')
    expect(resolveSelection(roots, { key: 'service:gone', path: ['gone'] })?.kind).toBe('services')
  })

  it('пустое дерево — null', () => {
    expect(resolveSelection([], { key: null, path: ['nope'] })).toBeNull()
  })
})

describe('dtoUsages (№36)', () => {
  it('endpoint, который выбрал Dto как Request, и Dto с полем object на него', () => {
    const service = byPath(buildTree(data), 'maker-gui')
    expect(dtoUsages(service, 'req').map((n) => n.key)).toEqual(['endpoint:ep'])
    expect(dtoUsages(service, 'res').map((n) => n.key)).toEqual(['endpoint:ep', 'dto:req'])
  })

  it('endpoint в Used by подписан контроллером: «контроллер / endpoint»', () => {
    const service = byPath(buildTree(data), 'maker-gui')
    expect(dtoUsages(service, 'res').map(usageLabel)).toEqual(['field / create', 'FieldCreate'])
  })

  it('Dto, которого никто не использует — пусто', () => {
    const service = byPath(buildTree(data), 'maker-gui')
    expect(dtoUsages(service, 'nobody')).toEqual([])
  })
})

describe('hash', () => {
  it('путь из имён переживает спецсимволы', () => {
    const path = ['svc', 'api', 'controllers', 'a/b c']
    expect(pathFromHash(hashFromPath(path))).toEqual(path)
  })

  it('пустой или битый хэш — пустой путь', () => {
    expect(pathFromHash('')).toEqual([])
    expect(pathFromHash('#%E0%A4%A')).toEqual([])
  })
})

describe('сегмент адреса — текущее имя, у пустого или дублирующего — id (№13)', () => {
  const svc = (entities: TreeGet['services'][number]['entities']): TreeGet => ({
    templates: ['go'], field_types: [], column_types: [],
    services: [{ clients: [], has_clients: false, draft: false, errors: [], id: 'svc', name: 'shop', template: 'go', has_migrations: false, has_docker: false, saved_name: '', migration: null,
      has_entities: true, has_api: false, fixed: false, entities, controllers: [], requests: [], responses: [] }],
  })
  const table = (id: string, name: string) => ({ draft: name === '', errors: [], id, saved_name: '', name, attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] })

  it('два узла с одним именем: первый — имя, второй — id', () => {
    const tables = flatten(buildTree(svc([table('a', 'tag'), table('b', 'tag')]))).filter((n) => n.kind === 'entity')
    expect(tables.map((t) => t.path.at(-1))).toEqual(['tag', 'b'])
  })

  it('узел с пустым именем — адрес по id', () => {
    const [draft] = flatten(buildTree(svc([table('d', '')]))).filter((n) => n.kind === 'entity')
    expect(draft.path.at(-1)).toBe('d')
    expect(resolveSelection(buildTree(svc([table('d', '')])), { key: null, path: draft.path })?.key).toBe('entity:d')
  })
})

describe('ручной клиент (№31)', () => {
  const manual: TreeClient = { id: 'mc', name: 'breed', saved_name: 'breed', source: '', source_id: null, url: 'http://b', timeout_ms: 10000, retries: 0,
    endpoints: [{ id: 'mm', name: 'Create', saved_name: 'Create', method: 'POST', path: '/breeds', full_path: '/breeds', draft: false, request_id: 'mq-d', response_id: null, errors: [], source_id: null, timeout_ms: null, retries: null }],
    requests: [{ id: 'mq', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [{ id: 'mq-d', name: 'BreedCreate', saved_name: 'BreedCreate', fields: [], draft: false, errors: [], source_id: null }] }],
    responses: [{ id: 'mr', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [] }], stale: [], draft: false, errors: [] }

  const clientNodeOf = (client: TreeClient) => {
    const [shop] = buildTree({ ...data, services: [{ ...goService, has_clients: true, clients: [client] }] })[0].children
    return shop.children.find((c) => c.kind === 'clients')?.children[0] ?? null
  }

  it('дерево: методы и Requests с Responses — под клиентом; Dto лежат прямо в разделе', () => {
    const node = clientNodeOf(manual)
    expect(node?.children.map((c) => [c.kind, c.name])).toEqual([['endpoint', 'Create'], ['dtoSection', 'Requests'], ['dtoSection', 'Responses']])
    const requests = node?.children[1]
    expect(requests?.id).toBe('mq')
    expect(requests?.children.map((c) => [c.kind, c.name])).toEqual([['dto', 'BreedCreate']])
  })

  it('клиент к сервису остаётся листом', () => {
    const node = clientNodeOf({ ...manual, source: 'maker-gui', source_id: 'src' })
    expect(node?.children).toEqual([])
  })
})

describe('Used by страниц endpoint и таблицы (№34)', () => {
  function service(id: string, name: string, extra: Partial<TreeService>): TreeService {
    return { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: name, migration: null,
      id, name, template: 'go', has_entities: true, has_api: true, fixed: false, entities: [], controllers: [], requests: [], responses: [], ...extra }
  }

  function clientOf(id: string, name: string, endpoints: TreeEndpoint[]): TreeClient {
    return { id, name, saved_name: name, source: 'shop', source_id: 'shop-id', url: '', timeout_ms: 10000, retries: 0, endpoints, requests: [], responses: [], stale: [], draft: false, errors: [] }
  }

  const product: TreeEntity = { draft: false, errors: [], id: 'product', saved_name: 'product', name: 'product', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }
  const orderItem: TreeEntity = { draft: false, errors: [], id: 'order-item', saved_name: 'order_item', name: 'order_item', m2m: false, link_columns: [], link_tables: [], relations: [],
    attributes: [
      { ...attribute('uid', 'user_id'), type: 'ek', ek_service: 'shop', ek_table: 'product', ek_type: 'int', draft: true },
      { ...attribute('pid', 'product_id'), type: 'ek', ek_service: 'shop', ek_table: 'product', ek_type: 'int' },
      { ...attribute('oth', 'other_id'), type: 'ek', ek_service: 'shop', ek_table: 'other', ek_type: 'int' },
    ] }
  const shop = service('shop-id', 'shop', { entities: [product], controllers: [{ id: 'ctl', name: 'api', saved_name: 'api', path: '/api', draft: false, errors: [],
    endpoints: [endpoint('ep', 'create'), endpoint('ep2', 'list')] }] })
  const order = service('order-id', 'order', { has_clients: true, entities: [orderItem],
    clients: [clientOf('cl', 'catalog', [{ ...endpoint('cep', 'create'), source_id: 'ep' }])] })
  const roots = buildTree({ templates: [], field_types: [], column_types: [], services: [shop, order] })

  it('endpoint, который выбрал клиент другого сервиса, — с подписью «сервис / клиент»', () => {
    expect(endpointUsages(roots, 'ep').map((u) => [u.node.kind, u.label])).toEqual([['client', 'order / catalog']])
  })

  it('endpoint, который никто не выбрал, — пусто', () => {
    expect(endpointUsages(roots, 'ep2')).toEqual([])
  })

  it('таблица, на которую ссылаются EK других сервисов, — по строке на колонку, черновик помечен', () => {
    const table = flatten(roots).find((n) => n.kind === 'entity' && n.id === 'product')
    if (!table) throw new Error('нет таблицы')
    expect(tableUsages(roots, table).map((u) => [u.node.id, u.label, u.draft])).toEqual([
      ['order-item', 'order / order_item / user_id', true],
      ['order-item', 'order / order_item / product_id', false],
    ])
  })

  it('таблица, на которую никто не ссылается, — пусто', () => {
    const table = flatten(roots).find((n) => n.kind === 'entity' && n.id === 'order-item')
    if (!table) throw new Error('нет таблицы')
    expect(tableUsages(roots, table)).toEqual([])
  })
})
