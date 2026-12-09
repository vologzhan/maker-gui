import { describe, expect, it } from 'vitest'
import type { TreeField, TreeGet } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import { createFieldBody, dtoRemoveText, endpointDtoNames, fieldRows, hasFieldsOf, newDtoName, newFieldName } from './fieldRows'
import { typeOptions } from '../fieldType'

const plain: TreeField = {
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

describe('newFieldName', () => {
  it('имя field_1, если field занят в этой части', () => {
    expect(newFieldName([{ ...plain, name: 'field' }])).toBe('field_1')
  })

  it('имя field, если в этой части свободно, даже если в другой части занято', () => {
    const response = [{ ...plain, name: 'title' }]
    expect(newFieldName(response)).toBe('field')
  })
})

describe('createFieldBody', () => {
  it('тело создания: родитель, часть, пустые тип и источник', () => {
    expect(createFieldBody('ep', 'request', [{ ...plain, name: 'field' }], 'new')).toEqual({
      parent_id: 'ep', id: 'new', part: 'request', name: 'field_1', type: '', array: false, optional: false, source: '',
    })
  })
})

describe('endpointDtoNames', () => {
  const data: TreeGet = {
    templates: [],
    services: [{
      id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
      has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [],
      controllers: [{
        id: 'ctl', name: 'item', path: '/api/item',
        dtos: [{ id: 'd1', name: 'ItemDto', fields: [] }],
        endpoints: [{ id: 'ep', name: 'list', method: 'Get', path: '', full_path: '', draft: false, missing: [], request: [], response: [] }],
      }],
    }],
  }

  it('варианты типа содержат DTO-типы контроллера из его данных', () => {
    const ep = flatten(buildTree(data)).find((n) => n.kind === 'endpoint')
    if (!ep) throw new Error('нет endpoint')
    expect(typeOptions(endpointDtoNames(ep))).toContain('ItemDto')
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

  it('имя нового типа dto_1, если dto занят среди типов контроллера', () => {
    expect(newDtoName([{ id: 'd', name: 'dto', fields: [] }])).toBe('dto_1')
    expect(newDtoName([])).toBe('dto')
  })

  it('текст удаления типа содержит счётчик полей (FAQ 7)', () => {
    expect(dtoRemoveText(2)).toContain('полей: 2')
    expect(dtoRemoveText(0)).not.toContain('полей')
  })
})
