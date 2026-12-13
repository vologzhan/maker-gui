import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeRelation, TreeService } from '../../api/response/tree'
import { attributeUpdate, controllerUpdate, endpointUpdate, entityUpdate, fieldUpdate, httpMethod, relationUpdate, serviceUpdate } from './requests'

const column: TreeAttribute = { id: 'col', saved_name: '', saved_type: '', name_db: 'title', type: 'text', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
  nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
}

describe('attributeUpdate', () => {
  it('шлёт все поля колонки, меняется только указанное', () => {
    expect(attributeUpdate(column, { nullable: true })).toEqual({
      id: 'col', name_db: 'title', type: 'text', length: 0, default: '', fk_table: '',
      nullable: true, primary_key: false, unique: false, version: '', choices: [],
    })
  })

  it('после перечитывания дерева запрос собирается из новых значений (FAQ 23, 409)', () => {
    const fresh: TreeAttribute = { ...column, type: 'int' }
    expect(attributeUpdate(fresh, { default: '0' }).type).toBe('int')
  })

  it('смена fk на другой тип очищает FK-таблицу (иначе 400 «fk_table: only for type fk»)', () => {
    const fk: TreeAttribute = { ...column, name_db: 'user_id', type: 'fk', fk_table: 'user', fk_column: 'id', fk_type: 'uuid' }
    expect(attributeUpdate(fk, { type: 'int' }).fk_table).toBe('')
    expect(attributeUpdate(fk, { nullable: true }).fk_table).toBe('user')
  })

  it('смена fk с таблицей на другой тип и смена FK-таблицы сохраняют имя колонки', () => {
    const fk: TreeAttribute = { ...column, name_db: 'user_id', type: 'fk', fk_table: 'user', fk_column: 'id', fk_type: 'int' }
    expect(attributeUpdate(fk, { type: 'int' }).name_db).toBe('user_id')
    expect(attributeUpdate(fk, { fk_table: 'tag' }).name_db).toBe('user_id')
  })

  it('смена типа PK очищает default: uuid → serial (иначе 400 «primary_key: default is not allowed»)', () => {
    const pk: TreeAttribute = { ...column, name_db: 'uuid', type: 'uuid', default: 'gen_random_uuid()', primary_key: true, pk_row: true }
    expect(attributeUpdate(pk, { type: 'int' }).default).toBe('')
    expect(attributeUpdate(pk, { nullable: false }).default).toBe('gen_random_uuid()')
  })

  it('смена типа сбрасывает default, который новому типу не подходит', () => {
    const created: TreeAttribute = { ...column, name_db: 'created_at', type: 'datetime', default: 'now()' }
    expect(attributeUpdate(created, { type: 'int' }).default).toBe('')
    expect(attributeUpdate(created, { type: 'date' }).default).toBe('now()')
  })

  it('подходящий default остаётся: 0 при int → float, NULL при включённом Nullable', () => {
    const zero: TreeAttribute = { ...column, type: 'int', default: '0' }
    expect(attributeUpdate(zero, { type: 'float' }).default).toBe('0')
    const nul: TreeAttribute = { ...column, type: 'int', nullable: true, default: 'NULL' }
    expect(attributeUpdate(nul, { type: 'string' }).default).toBe('NULL')
  })

  it('выключение Nullable сбрасывает NULL; правка без смены типа и Nullable default не трогает', () => {
    const nul: TreeAttribute = { ...column, type: 'int', nullable: true, default: 'NULL' }
    expect(attributeUpdate(nul, { nullable: false }).default).toBe('')
    const custom: TreeAttribute = { ...column, type: 'int', default: 'nextval(1)' }
    expect(attributeUpdate(custom, { unique: true }).default).toBe('nextval(1)')
    expect(attributeUpdate(custom, { type: 'float', default: '1.5' }).default).toBe('1.5')
  })

  it('смена string на другой тип сбрасывает длину', () => {
    const str: TreeAttribute = { ...column, type: 'string', length: 255 }
    expect(attributeUpdate(str, { type: 'int' }).length).toBe(0)
    expect(attributeUpdate(str, { nullable: true }).length).toBe(255)
  })
})

describe('entityUpdate', () => {
  it('переименование связки шлёт галочку m2m и пустую пару — связка и пара не меняются', () => {
    const link: TreeEntity = { draft: false, errors: [], id: 'pt', saved_name: '', name: 'post_tag', m2m: true, link_columns: [], link_tables: [], attributes: [], relations: [] }
    expect(entityUpdate(link, { name: 'tag_post' })).toEqual({ id: 'pt', name: 'tag_post', m2m: true, link_columns: [], link_tables: [], version: '', choices: [] })
    expect(entityUpdate({ ...link, m2m: false }, { name: 'x' })).toEqual({ id: 'pt', name: 'x', m2m: false, link_columns: [], link_tables: [], version: '', choices: [] })
  })
})

const controller: TreeController = { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'field', path: '/api/field', endpoints: [], dtos: [] }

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
  id: 'ep', saved_name: '', name: 'create', method: 'Post', path: '/create', full_path: '/api/field/create',
  draft: false, errors: [], request: [], response: [],
}

describe('endpointUpdate', () => {
  it('метод уходит в верхнем регистре', () => {
    expect(endpointUpdate(endpoint, { name: 'make' })).toEqual({ id: 'ep', name: 'make', method: 'POST', path: '/create' })
  })

  it('смена метода не меняет путь', () => {
    expect(endpointUpdate(endpoint, { method: 'PUT' })).toEqual({ id: 'ep', name: 'create', method: 'PUT', path: '/create' })
  })
})

const bodyField: TreeField = { id: 'f', saved_name: '', name: 'title', type: 'string', array: false, optional: false, source: 'body', draft: false, errors: [] }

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

describe('имя узла в запросе правки (FAQ 9)', () => {
  it('правка другого поля шлёт текущее имя колонки и поля', () => {
    expect(attributeUpdate({ ...column, name_db: 'title' }, { type: 'int' }).name_db).toBe('title')
    expect(fieldUpdate({ ...bodyField, name: 'title' }, { type: 'int' }).name).toBe('title')
  })

  it('контроллер и endpoint без отметки (№19): правка другого поля шлёт текущее имя', () => {
    expect(controllerUpdate({ ...controller, name: 'new_controller' }, { path: '/x' }).name).toBe('new_controller')
    expect(endpointUpdate({ ...endpoint, name: 'new_endpoint' }, { method: 'GET' }).name).toBe('new_endpoint')
  })

  it('заданное имя уходит как есть', () => {
    expect(attributeUpdate(column, { name_db: 'title' }).name_db).toBe('title')
    expect(fieldUpdate(bodyField, { name: 'x' }).name).toBe('x')
  })
})

describe('relationUpdate (FAQ 36, 45, 53)', () => {
  it('шлёт id связи и новое имя; пустое имя — автоимя на бэкенде', () => {
    const rel: TreeRelation = { id: 'rel', name: 'Parent', kind: 'belongs-to', table: 'category', join_from: 'parent_id', join_to: 'id', placeholder: '', warn: '', errors: [] }
    expect(relationUpdate(rel, 'Up')).toEqual({ id: 'rel', name: 'Up' })
    expect(relationUpdate(rel, '')).toEqual({ id: 'rel', name: '' })
  })
})

describe('serviceUpdate', () => {
  it('переименование сохраняет набор: запрос несёт текущий template', () => {
    const d = { id: 'svc', name: 'shop', template: 'go' } as TreeService
    expect(serviceUpdate(d, { name: 'store' })).toEqual({ id: 'svc', name: 'store', template: 'go' })
  })

  it('смена набора черновика сохраняет имя', () => {
    const d = { id: 'svc', name: '', template: 'go' } as TreeService
    expect(serviceUpdate(d, { template: 'maker' })).toEqual({ id: 'svc', name: '', template: 'maker' })
  })
})
