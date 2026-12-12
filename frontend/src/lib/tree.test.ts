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
  return { id, name, type: 'string', array: false, optional: false, source: 'json', draft, errors: draft ? [{ name: 'type', message: 'required' }] : [] }
}

function attribute(id: string, name: string): TreeAttribute {
  return { id, name_db: name, type: 'text', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
    nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
  }
}

function endpoint(id: string, name: string, request: TreeField[] = [], response: TreeField[] = []): TreeEndpoint {
  return { id, name, method: 'Post', path: '/x', full_path: '/api/x/x', draft: false, errors: [], request, response }
}

const goService: TreeService = { draft: false, errors: [], has_migrations: true, has_docker: false, saved_name: '', migration: null,
  id: 'go-id',
  name: 'shop',
  template: 'go',
  has_entities: true,
  has_controllers: true,
  has_fields: false,
  fixed: false,
  entities: [{ draft: false, errors: [], id: 'ent', name: 'product', attributes: [attribute('col', 'title')], m2m: false, relations: [] }],
  controllers: [],
}

const makerService: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'maker-id',
  name: 'maker-gui',
  template: 'maker',
  has_entities: false,
  has_controllers: true,
  has_fields: true,
  fixed: true,
  entities: [],
  controllers: [
    { draft: false, errors: [], 
      id: 'ctl',
      name: 'field',
      path: '/api/field',
      endpoints: [
        endpoint('ep', 'create', [field('f1', 'name'), field('f2', 'kind', true)], [field('r1', 'id')]),
      ],
      dtos: [{ draft: false, errors: [], id: 'dto', name: 'FieldItem', fields: [field('d1', 'value')] }],
    },
  ],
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

  it('сервис go получает разделы «Контроллеры» и «Таблицы»', () => {
    const roots = buildTree(data)[0].children
    const go = roots[0]
    expect(go.name).toBe('shop')
    expect(go.children.map((c) => c.kind)).toEqual(['controllers', 'entities'])
    expect(go.children.map((c) => c.name)).toEqual(['Controllers', 'Tables'])
  })

  it('сервис maker получает только раздел «Контроллеры»', () => {
    const maker = buildTree(data)[0].children[1]
    expect(maker.children.map((c) => c.kind)).toEqual(['controllers'])
  })

  it('колонки не строятся в дереве: таблица — листовой узел (п. 8 TASK)', () => {
    const table = byPath(buildTree(data), 'shop', 'entities', 'product')
    expect(table.kind).toBe('entity')
    expect(table.children).toEqual([])
    expect(flatten(buildTree(data)).map((n) => n.kind)).not.toContain('attribute')
  })

  it('endpoint без детей: поля Request и Response в дереве не показываются (FAQ 2)', () => {
    const ep = byPath(buildTree(data), 'maker-gui', 'controllers', 'field', 'create')
    expect(ep.kind).toBe('endpoint')
    expect(ep.children).toEqual([])
  })

  it('у черновика endpoint тоже нет детей', () => {
    const draft: TreeEndpoint = { ...endpoint('ep-draft', 'archive'), draft: true, errors: [{ name: 'method', message: 'required' }] }
    const svc: TreeService = {
      ...makerService,
      controllers: [{ ...makerService.controllers[0], endpoints: [draft] }],
    }
    const ep = byPath(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] }), 'maker-gui', 'controllers', 'field', 'archive')
    expect(ep.draft).toBe(true)
    expect(ep.children).toEqual([])
  })

  it('draft и errors узла дерева берутся из данных всех видов', () => {
    const errors = [{ name: 'name', message: 'required' }]
    const svc: TreeService = {
      ...makerService,
      draft: true,
      errors,
      controllers: [{ ...makerService.controllers[0], draft: true, errors }],
    }
    const roots = buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })
    const service = byPath(roots, 'maker-gui')
    expect(service.draft).toBe(true)
    expect(service.errors).toEqual(errors)
    const ctl = byPath(roots, 'maker-gui', 'controllers', 'field')
    expect(ctl.draft).toBe(true)
    expect(ctl.errors).toEqual(errors)
  })

  it('под контроллером нет раздела «Типы DTO» (FAQ 4): только endpoint', () => {
    const ctl = byPath(buildTree(data), 'maker-gui', 'controllers', 'field')
    expect(ctl.children.map((c) => c.kind)).toEqual(['endpoint'])
    expect(flatten(buildTree(data)).some((n) => n.name === 'FieldItem' || n.name === 'Dto types')).toBe(false)
  })

  it('меню: фиксированный сервис без меню, сервис — меню сервиса, разделы — раздел, элементы — элемент', () => {
    const roots = buildTree(data)[0].children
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
    expect(resolveLegacyPath(['shop', 'entities', 'product', 'title'])).toEqual(['shop', 'entities', 'product'])
  })
})

describe('resolveSelection', () => {
  it('находит узел по ключу', () => {
    const roots = buildTree(data)[0].children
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

  it('узла больше нет — ближайший существующий раздел выше', () => {
    const roots = buildTree(data)
    expect(resolveSelection(roots, { key: 'entity:gone', path: ['shop', 'entities', 'gone'] })?.kind).toBe('entities')
    expect(resolveSelection(roots, { key: 'controller:gone', path: ['maker-gui', 'controllers', 'gone'] })?.kind).toBe('controllers')
    expect(resolveSelection(roots, { key: 'service:gone', path: ['gone'] })?.kind).toBe('services')
    expect(resolveSelection(roots, { key: 'endpoint:gone', path: ['maker-gui', 'controllers', 'field', 'gone'] })?.kind).toBe('controller')
  })

  it('пустое дерево — null', () => {
    expect(resolveSelection([], { key: null, path: ['nope'] })).toBeNull()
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

describe('сегмент адреса — текущее имя, у пустого или дублирующего — id (№13)', () => {
  const svc = (entities: TreeGet['services'][number]['entities']): TreeGet => ({
    templates: ['go'], field_types: [], column_types: [],
    services: [{ draft: false, errors: [], id: 'svc', name: 'shop', template: 'go', has_migrations: false, has_docker: false, saved_name: '', migration: null,
      has_entities: true, has_controllers: false, has_fields: false, fixed: false, entities, controllers: [] }],
  })
  const table = (id: string, name: string) => ({ draft: name === '', errors: [], id, name, attributes: [], m2m: false, relations: [] })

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
