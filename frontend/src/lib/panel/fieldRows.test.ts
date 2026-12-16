import { describe, expect, it } from 'vitest'
import type { TreeClient, TreeDto, TreeDtoFile, TreeField, TreeGet, TreeService } from '../../api/response/tree'
import { defaultSources, NO_SOURCES } from '../fieldType'
import { buildTree, flatten, type TreeNode } from '../tree'
import { createFieldBody, dtoGroups, dtoSelectGroups, queryOnly } from './fieldRows'

describe('createFieldBody', () => {
  it('поле Request у GET-endpoint: источник query, тип и id переданные', () => {
    expect(createFieldBody('dto', 'new', 'int', '', defaultSources('request', true))).toEqual({
      parent_id: 'dto', id: 'new', name: '', type: 'int', array: false, optional: false, header: '', draft: true,
      from_path: false, from_header: false, from_body: false, from_query: true, dto_id: undefined,
    })
  })

  it('поле Request у POST-endpoint — body; поле Response без источников', () => {
    expect(createFieldBody('dto', 'new', 'int', '', defaultSources('request', false)).from_body).toBe(true)
    expect(createFieldBody('dto', 'new', 'int', '', defaultSources('response', true))).toMatchObject(NO_SOURCES)
  })

  it('тип object получает id Dto', () => {
    expect(createFieldBody('dto', 'new', 'object', 'd1', NO_SOURCES).dto_id).toBe('d1')
  })
})

function file(id: string, name: string, dtoNames: string[]): TreeDtoFile {
  return { id, saved_name: '', name, draft: false, errors: [], dtos: dtoNames.map((n) => ({ source_id: null, id: `${id}-${n}`, saved_name: '', name: n, fields: [], draft: false, errors: [] })) }
}

const service: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_api: true, fixed: true, entities: [],
  controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item',
    endpoints: [{ retries: null, source_id: null, timeout_ms: null, id: 'ep', saved_name: '', name: 'list', method: 'Get', path: '', full_path: '', draft: false, errors: [], request_id: 'f-alpha-A1', response_id: null }],
  }],
  requests: [file('f-zeta', 'zeta', ['Z1']), file('f-item', 'item', ['ItemIn', 'AItem']), file('f-alpha', 'alpha', ['A1'])],
  responses: [file('f-res', 'item', ['ItemOut'])],
}

const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [service] }

function nodeOf(kind: TreeNode['kind'], id: string): TreeNode {
  const hit = flatten(buildTree(data)).find((n) => n.kind === kind && n.id === id)
  if (!hit) throw new Error(`нет ${kind} ${id}`)
  return hit
}

describe('dtoGroups (№21, 22)', () => {
  it('первый файл — с именем контроллера, остальные по алфавиту; Dto внутри файла — как в данных', () => {
    expect(dtoGroups(service, 'request', 'item')).toEqual([
      { key: 'f-item', file: 'item', dtos: [{ id: 'f-item-ItemIn', name: 'ItemIn' }, { id: 'f-item-AItem', name: 'AItem' }] },
      { key: 'f-alpha', file: 'alpha', dtos: [{ id: 'f-alpha-A1', name: 'A1' }] },
      { key: 'f-zeta', file: 'zeta', dtos: [{ id: 'f-zeta-Z1', name: 'Z1' }] },
    ])
  })

  it('Dto-черновик без имени попадает в группу под своим id', () => {
    const drafts = { ...service, requests: [file('f-d', 'zeta', [''])] }
    expect(dtoGroups(drafts, 'request', 'zeta')).toEqual([{ key: 'f-d', file: 'zeta', dtos: [{ id: 'f-d-', name: 'f-d-' }] }])
  })

  it('раздел Response берёт свои файлы; нет файла с именем контроллера — чистый алфавит', () => {
    expect(dtoGroups(service, 'response', 'nobody').map((g) => g.file)).toEqual(['item'])
    expect(dtoGroups(service, 'request', 'nobody').map((g) => g.file)).toEqual(['alpha', 'item', 'zeta'])
  })
})

describe('queryOnly (№34)', () => {
  it('Dto только у GET-endpoint — query', () => {
    expect(queryOnly(nodeOf('dto', 'f-alpha-A1'))).toBe(true)
  })

  it('Dto без endpoint — не query', () => {
    expect(queryOnly(nodeOf('dto', 'f-item-ItemIn'))).toBe(false)
  })

  it('Dto, вложенный object-полем в другой Dto, — не query, даже если endpoint GET', () => {
    const inner: TreeField = { source_id: null, id: 'fx', saved_name: '', name: 'inner', type: 'object', dto_id: 'f-alpha-A1', array: false, optional: false, header: '', from_path: false, from_header: false, from_body: false, from_query: false, draft: false, errors: [] }
    const holderDto: TreeDto = { source_id: null, id: 'f-item-H', saved_name: '', name: 'Holder', draft: false, errors: [], fields: [inner] }
    const holder: TreeDtoFile = { ...file('f-item', 'item', []), dtos: [holderDto] }
    const withHolder: TreeGet = { ...data, services: [{ ...service, requests: [holder, file('f-alpha', 'alpha', ['A1'])] }] }
    const dto = flatten(buildTree(withHolder)).find((n) => n.kind === 'dto' && n.id === 'f-alpha-A1')
    if (!dto) throw new Error('нет Dto')
    expect(queryOnly(dto)).toBe(false)
  })
})

describe('группы с одним именем файла (замечание 2)', () => {
  it('два файла с одним именем — разные ключи групп', () => {
    const twin = { ...service, requests: [file('f-a', 'order', ['X']), file('f-b', 'order', ['Y'])] }
    expect(dtoGroups(twin, 'request', 'nobody').map((g) => g.key)).toEqual(['f-a', 'f-b'])
  })
})

describe('dtoSelectGroups: варианты select у endpoint (№21)', () => {
  it('группы по файлам, файл контроллера endpoint — первым; значения — id Dto', () => {
    const groups = dtoSelectGroups(nodeOf('endpoint', 'ep'), 'request')
    expect(groups.map((g) => g.label)).toEqual(['item', 'alpha', 'zeta'])
    expect(groups[0].options).toEqual([{ value: 'f-item-ItemIn', label: 'ItemIn' }, { value: 'f-item-AItem', label: 'AItem' }])
  })
})

describe('область API: ручной клиент (№31)', () => {
  const manual: TreeClient = { id: 'mc', name: 'breed', saved_name: 'breed', source: '', source_id: null, url: '', timeout_ms: 10000, retries: 0,
    endpoints: [{ id: 'mm', name: 'Create', saved_name: 'Create', method: 'POST', path: '/breeds', full_path: '/breeds', draft: false, request_id: 'mq-d', response_id: null, errors: [], source_id: null, timeout_ms: null, retries: null }],
    requests: [{ id: 'mq', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [{ id: 'mq-d', name: 'BreedCreate', saved_name: 'BreedCreate', fields: [], draft: false, errors: [], source_id: null }] }],
    responses: [{ id: 'mr', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [] }], stale: [], draft: false, errors: [] }
  const roots = buildTree({ ...data, services: [{ ...service, has_clients: true, clients: [manual] }] })

  it('список Request метода клиента — только Dto этого клиента', () => {
    const method = flatten(roots).find((n) => n.kind === 'endpoint' && n.id === 'mm')
    expect(method).toBeDefined()
    expect(dtoSelectGroups(method as TreeNode, 'request').map((g) => [g.key, g.options.map((o) => o.value)])).toEqual([['mq', ['mq-d']]])
  })

  it('список Request endpoint сервиса не меняется', () => {
    const ep = flatten(roots).find((n) => n.kind === 'endpoint' && n.id === 'ep') as TreeNode
    expect(dtoSelectGroups(ep, 'request').map((g) => g.key)).toEqual(['f-item', 'f-alpha', 'f-zeta'])
  })
})
