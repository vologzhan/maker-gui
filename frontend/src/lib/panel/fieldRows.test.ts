import { describe, expect, it } from 'vitest'
import type { TreeField, TreeGet } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import { createFieldBody, dtoRemoveText, endpointDtoNames, fieldRows, hasFieldsOf } from './fieldRows'
import { typeOptions } from '../fieldType'

const plain: TreeField = { default_name: false,
  id: 'f1', name: 'title', type: 'string', array: false, optional: false, source: 'body', draft: false, missing: [], error: '',
}
const pathField: TreeField = { ...plain, id: 'p1', name: 'id', type: 'uuid', source: 'path' }

describe('fieldRows', () => {
  it('path-поле request: имя и источник заблокированы, удалить нельзя', () => {
    const [row] = fieldRows([pathField], 'request')
    expect(row.locks.name).toBe(true)
    expect(row.locks.source).toBe(true)
    expect(row.removable).toBe(false)
  })

  it('обычное поле request: имя и источник свободны, удалить можно, источник есть', () => {
    const [row] = fieldRows([plain], 'request')
    expect(row.locks.name).toBe(false)
    expect(row.locks.source).toBe(false)
    expect(row.locks.hasSource).toBe(true)
    expect(row.removable).toBe(true)
  })

  it('response: колонки источника нет', () => {
    const [row] = fieldRows([{ ...plain, source: '' }], 'response')
    expect(row.locks.hasSource).toBe(false)
  })
})

describe('createFieldBody', () => {
  it('новое поле request у GET-endpoint: источник query, тип — переданный (TASK 3, 12)', () => {
    expect(createFieldBody('ep', 'request', 'new', 'int', 'GET')).toEqual({
      parent_id: 'ep', id: 'new', part: 'request', name: '', type: 'int', array: false, optional: false, source: 'query',
    })
  })

  it('новое поле request у POST-endpoint: источник body', () => {
    expect(createFieldBody('ep', 'request', 'new', 'int', 'POST').source).toBe('body')
  })

  it('поля response и dto создаются без источника', () => {
    expect(createFieldBody('ep', 'response', 'new', 'int', 'GET').source).toBe('')
    expect(createFieldBody('dto', 'dto', 'new', 'int', 'GET').source).toBe('')
  })
})

describe('endpointDtoNames', () => {
  const data: TreeGet = {
    templates: [], field_types: [], column_types: [], services: [{ default_name: false, has_migrations: false, migration: null,
      id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
      has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [],
      controllers: [{ default_name: false,
        id: 'ctl', name: 'item', path: '/api/item',
        dtos: [{ default_name: false, id: 'd1', name: 'ItemDto', fields: [] }],
        endpoints: [{ default_name: false, id: 'ep', name: 'list', method: 'Get', path: '', full_path: '', draft: false, missing: [], request: [], response: [] }],
      }],
    }],
  }

  it('варианты типа содержат DTO-типы контроллера из его данных', () => {
    const ep = flatten(buildTree(data)).find((n) => n.kind === 'endpoint')
    if (!ep) throw new Error('нет endpoint')
    expect(typeOptions(['int'], endpointDtoNames(ep))).toContain('ItemDto')
  })

  it('hasFieldsOf: у сервиса maker поля есть', () => {
    const ep = flatten(buildTree(data)).find((n) => n.kind === 'endpoint')
    if (!ep) throw new Error('нет endpoint')
    expect(hasFieldsOf(ep)).toBe(true)
  })
})

describe('DTO-тип: строки, имя и текст удаления', () => {
  it('поле DTO: без источника, удалить можно', () => {
    const [row] = fieldRows([plain], 'dto')
    expect(row.locks.hasSource).toBe(false)
    expect(row.removable).toBe(true)
  })

  it('текст удаления типа содержит счётчик полей (FAQ 7)', () => {
    expect(dtoRemoveText(2)).toContain('полей: 2')
    expect(dtoRemoveText(0)).not.toContain('полей')
  })
})
