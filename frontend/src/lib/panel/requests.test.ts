import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeField } from '../../api/response/tree'
import { attributeUpdate, controllerUpdate, endpointUpdate, fieldUpdate, httpMethod } from './requests'

const column: TreeAttribute = {
  id: 'col', name_db: 'title', type_db: 'text', default: '', fk_table: '', fk_type: '',
  nullable: false, primary_key: false, draft: false, missing: [],
}

describe('attributeUpdate', () => {
  it('шлёт все поля колонки, меняется только указанное', () => {
    expect(attributeUpdate(column, { nullable: true })).toEqual({
      id: 'col', name_db: 'title', type_db: 'text', default: '', fk_table: '', fk_type: '',
      nullable: true, primary_key: false,
    })
  })

  it('после перечитывания дерева запрос собирается из новых значений (FAQ 23, 409)', () => {
    const fresh: TreeAttribute = { ...column, type_db: 'int' }
    expect(attributeUpdate(fresh, { default: '0' }).type_db).toBe('int')
  })
})

const controller: TreeController = { id: 'ctl', name: 'field', path: '/api/field', endpoints: [], dtos: [] }

describe('controllerUpdate', () => {
  it('переименование шлёт текущий путь: следует ли он за именем, решает бэкенд (FAQ 15)', () => {
    expect(controllerUpdate(controller, { name: 'form' })).toEqual({ id: 'ctl', name: 'form', path: '/api/field' })
    const snake = { ...controller, name: 'foo_bar', path: '/api/foo_bar' }
    expect(controllerUpdate(snake, { name: 'baz' })).toEqual({ id: 'ctl', name: 'baz', path: '/api/foo_bar' })
  })

  it('смена пути без имени не трогает имя', () => {
    expect(controllerUpdate(controller, { path: '/x' })).toEqual({ id: 'ctl', name: 'field', path: '/x' })
  })
})

const endpoint: TreeEndpoint = {
  id: 'ep', name: 'create', method: 'Post', path: '/create', full_path: '/api/field/create',
  draft: false, missing: [], request: [], response: [],
}

describe('endpointUpdate', () => {
  it('метод уходит в верхнем регистре', () => {
    expect(endpointUpdate(endpoint, { name: 'make' })).toEqual({ id: 'ep', name: 'make', method: 'POST', path: '/create' })
  })

  it('смена метода не меняет путь', () => {
    expect(endpointUpdate(endpoint, { method: 'PUT' })).toEqual({ id: 'ep', name: 'create', method: 'PUT', path: '/create' })
  })
})

const bodyField: TreeField = { id: 'f', name: 'title', type: 'string', array: false, optional: false, source: 'body', draft: false, missing: [], error: '' }

describe('fieldUpdate', () => {
  it('меняет тип, остальное берётся из текущих данных', () => {
    expect(fieldUpdate(bodyField, { type: 'int' })).toEqual({
      id: 'f', name: 'title', type: 'int', array: false, optional: false, source: 'body',
    })
  })
})

describe('helpers', () => {
  it('httpMethod приводит метод записи шаблона к верхнему регистру', () => {
    expect(httpMethod('Post')).toBe('POST')
  })
})
