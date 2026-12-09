import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeEndpoint, TreeField, TreeGet, TreeService } from '../api/response/tree'
import {
  buildTree,
  countRemoved,
  flatten,
  hashFromPath,
  pathFromHash,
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

  it('endpoint с полями получает Request и Response, поля — под ними', () => {
    const ep = byPath(buildTree(data), 'maker-gui', 'controllers', 'field', 'create')
    expect(ep.children.map((c) => c.kind)).toEqual(['request', 'response'])
    const request = ep.children[0]
    expect(request.children.map((c) => c.name)).toEqual(['name', 'kind'])
    expect(request.children[1].draft).toBe(true)
    expect(request.children[1].missing).toEqual(['type'])
    expect(ep.children[1].children.map((c) => c.name)).toEqual(['id'])
  })

  it('у черновика endpoint нет Request и Response: поле под черновиком не создать', () => {
    const draft: TreeEndpoint = { ...endpoint('ep-draft', 'archive'), draft: true, missing: ['method'] }
    const svc: TreeService = {
      ...makerService,
      controllers: [{ ...makerService.controllers[0], endpoints: [draft] }],
    }
    const ep = byPath(buildTree({ templates: [], services: [svc] }), 'maker-gui', 'controllers', 'field', 'archive')
    expect(ep.draft).toBe(true)
    expect(ep.children).toEqual([])
  })

  it('под контроллером раздел «Типы DTO» с полями типа', () => {
    const ctl = byPath(buildTree(data), 'maker-gui', 'controllers', 'field')
    expect(ctl.children.map((c) => c.kind)).toEqual(['endpoint', 'dtos'])
    const dtoSection = byPath(buildTree(data), 'maker-gui', 'controllers', 'field', 'dtos')
    expect(dtoSection.children[0].name).toBe('FieldItem')
    expect(dtoSection.children[0].children[0].name).toBe('value')
  })

  it('меню: фиксированный сервис без меню, сервис — меню сервиса, разделы — раздел, элементы — элемент', () => {
    const roots = buildTree(data)
    expect(roots[1].menu).toBe('none')
    expect(roots[0].menu).toBe('service')
    expect(roots[0].children[0].menu).toBe('section')
    expect(byPath(roots, 'shop', 'entities', 'product').menu).toBe('item')
  })

  it('ключ узла — тип и id; у раздела и Request — id родителя', () => {
    const roots = buildTree(data)
    const ep = byPath(roots, 'maker-gui', 'controllers', 'field', 'create')
    expect(ep.key).toBe('endpoint:ep')
    expect(ep.children[0].key).toBe('request:ep')
    expect(byPath(roots, 'maker-gui', 'controllers', 'field', 'dtos').key).toBe('dtos:ctl')
  })
})

describe('countRemoved', () => {
  it('считает потомков без виртуальных разделов', () => {
    const ctl = byPath(buildTree(data), 'maker-gui', 'controllers', 'field')
    // endpoint, 2 поля request, 1 поле response, DTO-тип, его поле
    expect(countRemoved(ctl)).toBe(6)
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
