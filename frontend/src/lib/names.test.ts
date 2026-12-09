import { describe, expect, it } from 'vitest'
import type { TreeService } from '../api/response/tree'
import { defaultName, endpointNames } from './names'

describe('defaultName', () => {
  it('возвращает базовое имя, если оно свободно', () => {
    expect(defaultName([], 'table')).toBe('table')
  })

  it('берёт следующий суффикс после занятых', () => {
    expect(defaultName(['table', 'table_1'], 'table')).toBe('table_2')
  })

  it('заполняет первую дырку в суффиксах', () => {
    expect(defaultName(['table', 'table_2'], 'table')).toBe('table_1')
  })

  it('для сервисов go разделитель — дефис', () => {
    expect(defaultName(['service'], 'service', '-')).toBe('service-1')
  })
})

function service(sharedTypes: boolean): TreeService {
  return {
    id: 's',
    name: 'maker-gui',
    template: 'maker',
    has_entities: false,
    has_controllers: true,
    has_fields: true,
    route_paths: true,
    shared_types: sharedTypes,
    fixed: true,
    entities: [],
    controllers: [
      {
        id: 'c1',
        name: 'field',
        path: '/api/field',
        dtos: [],
        endpoints: [
          { id: 'e1', name: 'create', method: 'Post', path: '/', full_path: '/api/field', draft: false, missing: [], request: [], response: [] },
        ],
      },
      {
        id: 'c2',
        name: 'dto',
        path: '/api/dto',
        dtos: [],
        endpoints: [
          { id: 'e2', name: 'delete', method: 'Delete', path: '/:id', full_path: '/api/dto/:id', draft: false, missing: [], request: [], response: [] },
        ],
      },
    ],
  }
}

describe('endpointNames', () => {
  it('при shared_types уникальность на весь сервис', () => {
    expect(endpointNames(service(true), 'c1')).toEqual(['create', 'delete'])
  })

  it('без shared_types уникальность в рамках контроллера', () => {
    expect(endpointNames(service(false), 'c1')).toEqual(['create'])
  })
})
