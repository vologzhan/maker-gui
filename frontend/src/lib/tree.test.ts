import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeEndpoint, TreeField, TreeGet, TreeService } from '../api/response/tree'
import {
  buildTree,
  countRemoved,
  flatten,
  hashFromPath,
  pathFromHash,
  resolveLegacyPath,
  resolveSelection,
  type TreeNode,
} from './tree'

function field(id: string, name: string, draft = false): TreeField {
  return { id, name, type: 'string', array: false, optional: false, source: 'json', draft, missing: draft ? ['type'] : [], error: '' }
}

function attribute(id: string, name: string): TreeAttribute {
  return {
    id, name_db: name, type_db: 'text', default: '', fk_table: '', fk_type: '',
    nullable: false, primary_key: false, draft: false, missing: [],
  }
}

function endpoint(id: string, name: string, request: TreeField[] = [], response: TreeField[] = []): TreeEndpoint {
  return { id, name, method: 'Post', path: '/x', full_path: '/api/x/x', draft: false, missing: [], request, response }
}

const goService: TreeService = {
  id: 'go-id',
  name: 'shop',
  template: 'go',
  has_entities: true,
  has_controllers: true,
  has_fields: false,
  route_paths: false,
  shared_types: false,
  fixed: false,
  entities: [{ id: 'ent', name: 'product', attributes: [attribute('col', 'title')] }],
  controllers: [],
}

const makerService: TreeService = {
  id: 'maker-id',
  name: 'maker-gui',
  template: 'maker',
  has_entities: false,
  has_controllers: true,
  has_fields: true,
  route_paths: true,
  shared_types: true,
  fixed: true,
  entities: [],
  controllers: [
    {
      id: 'ctl',
      name: 'field',
      path: '/api/field',
      endpoints: [
        endpoint('ep', 'create', [field('f1', 'name'), field('f2', 'kind', true)], [field('r1', 'id')]),
      ],
      dtos: [{ id: 'dto', name: 'FieldItem', fields: [field('d1', 'value')] }],
    },
  ],
}

const data: TreeGet = { templates: ['go', 'maker'], services: [goService, makerService] }

function byPath(roots: TreeNode[], ...path: string[]): TreeNode {
  const hit = flatten(roots).find((n) => n.path.join('/') === path.join('/'))
  if (!hit) throw new Error(`нет узла ${path.join('/')}`)
  return hit
}

describe('buildTree', () => {
  it('сервис go получает разделы «Контроллеры» и «База данных»', () => {
    const roots = buildTree(data)
    const go = roots[0]
    expect(go.name).toBe('shop')
    expect(go.children.map((c) => c.kind)).toEqual(['controllers', 'entities'])
    expect(go.children.map((c) => c.name)).toEqual(['Контроллеры', 'База данных'])
  })

  it('сервис maker получает только раздел «Контроллеры»', () => {
    const maker = buildTree(data)[1]
    expect(maker.children.map((c) => c.kind)).toEqual(['controllers'])
  })

  it('таблица содержит колонки под собой', () => {
    const table = byPath(buildTree(data), 'shop', 'entities', 'product')
    expect(table.kind).toBe('entity')
    expect(table.children.map((c) => c.name)).toEqual(['title'])
  })

  it('endpoint без детей: поля Request и Response в дереве не показываются (FAQ 2)', () => {
    const ep = byPath(buildTree(data), 'maker-gui', 'controllers', 'field', 'create')
    expect(ep.kind).toBe('endpoint')
    expect(ep.children).toEqual([])
  })

  it('у черновика endpoint тоже нет детей', () => {
    const draft: TreeEndpoint = { ...endpoint('ep-draft', 'archive'), draft: true, missing: ['method'] }
    const svc: TreeService = {
      ...makerService,
      controllers: [{ ...makerService.controllers[0], endpoints: [draft] }],
    }
    const ep = byPath(buildTree({ templates: [], services: [svc] }), 'maker-gui', 'controllers', 'field', 'archive')
    expect(ep.draft).toBe(true)
    expect(ep.children).toEqual([])
  })

  it('под контроллером нет раздела «Типы DTO» (FAQ 4): только endpoint', () => {
    const ctl = byPath(buildTree(data), 'maker-gui', 'controllers', 'field')
    expect(ctl.children.map((c) => c.kind)).toEqual(['endpoint'])
    expect(flatten(buildTree(data)).some((n) => n.name === 'FieldItem' || n.name === 'Типы DTO')).toBe(false)
  })

  it('меню: фиксированный сервис без меню, сервис — меню сервиса, разделы — раздел, элементы — элемент', () => {
    const roots = buildTree(data)
    expect(roots[1].menu).toBe('none')
    expect(roots[0].menu).toBe('service')
    expect(roots[0].children[0].menu).toBe('section')
    expect(byPath(roots, 'shop', 'entities', 'product').menu).toBe('item')
  })

  it('ключ узла — тип и id', () => {
    const ep = byPath(buildTree(data), 'maker-gui', 'controllers', 'field', 'create')
    expect(ep.key).toBe('endpoint:ep')
  })
})

describe('countRemoved', () => {
  it('считает только узлы дерева: у контроллера — endpoint (FAQ 17)', () => {
    const ctl = byPath(buildTree(data), 'maker-gui', 'controllers', 'field')
    expect(countRemoved(ctl)).toBe(1)
  })
})

describe('resolveLegacyPath (FAQ 12)', () => {
  const svc = ['maker-gui', 'controllers', 'item']

  it('путь поля endpoint — к endpoint', () => {
    expect(resolveLegacyPath([...svc, 'list', 'request', 'title'])).toEqual([...svc, 'list'])
    expect(resolveLegacyPath([...svc, 'list', 'response'])).toEqual([...svc, 'list'])
  })

  it('путь DTO-типа и его поля — к контроллеру', () => {
    expect(resolveLegacyPath([...svc, 'dtos', 'tag'])).toEqual(svc)
    expect(resolveLegacyPath([...svc, 'dtos', 'tag', 'value'])).toEqual(svc)
  })

  it('endpoint с именем request не меняется; обычные пути без изменений', () => {
    expect(resolveLegacyPath([...svc, 'request'])).toEqual([...svc, 'request'])
    expect(resolveLegacyPath([...svc, 'list'])).toEqual([...svc, 'list'])
    expect(resolveLegacyPath(['shop', 'entities', 'product', 'title'])).toEqual(['shop', 'entities', 'product', 'title'])
  })
})

describe('resolveSelection', () => {
  it('находит узел по ключу', () => {
    const roots = buildTree(data)
    const hit = resolveSelection(roots, { key: 'endpoint:ep', path: [] })
    expect(hit?.name).toBe('create')
  })

  it('если id сменились, находит по пути из имён', () => {
    const renamed: TreeGet = {
      ...data,
      services: [goService, { ...makerService, controllers: [{ ...makerService.controllers[0], id: 'new-ctl', endpoints: [endpoint('new-ep', 'create', [], [])], dtos: [] }] }],
    }
    const hit = resolveSelection(buildTree(renamed), {
      key: 'endpoint:ep',
      path: ['maker-gui', 'controllers', 'field', 'create'],
    })
    expect(hit?.id).toBe('new-ep')
  })

  it('возвращает null, если пути больше нет', () => {
    expect(resolveSelection(buildTree(data), { key: null, path: ['nope'] })).toBeNull()
  })
})

describe('hash', () => {
  it('путь из имён переживает спецсимволы', () => {
    const path = ['svc', 'controllers', 'a/b c']
    expect(pathFromHash(hashFromPath(path))).toEqual(path)
  })

  it('пустой или битый хэш — пустой путь', () => {
    expect(pathFromHash('')).toEqual([])
    expect(pathFromHash('#%E0%A4%A')).toEqual([])
  })
})
