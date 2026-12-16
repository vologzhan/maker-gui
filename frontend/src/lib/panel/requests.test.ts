import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeRelation, TreeService } from '../../api/response/tree'
import { attributeUpdate, controllerUpdate, endpointUpdate, entityUpdate, fieldUpdate, httpMethod, relationUpdate, serviceUpdate } from './requests'

const column: TreeAttribute = { ek_column: '', ek_service: '', ek_table: '', ek_type: '', id: 'col', saved_name: '', saved_type: '', name_db: 'title', type: 'text', length: 0, default: '', fk_table: '', fk_column: '', fk_type: '',
  nullable: false, primary_key: false, unique: false, link: false, pk_row: false, draft: false, errors: [],
}

describe('attributeUpdate', () => {
  it('шлёт все поля колонки, меняется только указанное', () => {
    expect(attributeUpdate(column, { nullable: true })).toEqual({
      id: 'col', name_db: 'title', type: 'text', length: 0, default: '', fk_table: '',
      nullable: true, primary_key: false, unique: false, version: '', choices: [],
      ek_service: '', ek_table: '',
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

const controller: TreeController = { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'field', path: '/api/field', endpoints: [] }

describe('controllerUpdate', () => {
  it('переименование шлёт текущий путь: следует ли он за именем, решает бэкенд (FAQ 15)', () => {
    expect(controllerUpdate(controller, { name: 'form' })).toEqual({ id: 'ctl', name: 'form', path: '/api/field', version: '', choices: [] })
    const snake = { ...controller, name: 'foo_bar', path: '/api/foo_bar' }
    expect(controllerUpdate(snake, { name: 'baz' })).toMatchObject({ id: 'ctl', name: 'baz', path: '/api/foo_bar' })
  })

  it('смена пути без имени не трогает имя', () => {
    expect(controllerUpdate(controller, { path: '/x' })).toMatchObject({ id: 'ctl', name: 'field', path: '/x' })
  })
})

const endpoint: TreeEndpoint = { retries: null, source_id: null, timeout_ms: null, 
  id: 'ep', saved_name: '', name: 'create', method: 'Post', path: '/create', full_path: '/api/field/create',
  draft: false, errors: [], request_id: null, response_id: null,
}

describe('endpointUpdate', () => {
  it('метод уходит в верхнем регистре', () => {
    expect(endpointUpdate(endpoint, { name: 'make' })).toEqual({ id: 'ep', name: 'make', method: 'POST', path: '/create', version: '', choices: [] })
  })

  it('смена метода не меняет путь', () => {
    expect(endpointUpdate(endpoint, { method: 'PUT' })).toMatchObject({ id: 'ep', name: 'create', method: 'PUT', path: '/create' })
  })

  it('Request и Response сохраняются; null снимает выбор (undefined в запросе)', () => {
    const chosen = { ...endpoint, request_id: 'req', response_id: 'res' }
    expect(endpointUpdate(chosen, { name: 'x' })).toMatchObject({ request_id: 'req', response_id: 'res' })
    expect(endpointUpdate(chosen, { request_id: null }).request_id).toBeUndefined()
    expect(endpointUpdate(chosen, { response_id: 'other' }).response_id).toBe('other')
  })
})

const bodyField: TreeField = { source_id: null, id: 'f', saved_name: '', name: 'title', type: 'string', array: false, optional: false, header: '', draft: false, errors: [],
  from_path: false, from_header: false, from_body: true, from_query: false, dto_id: null }

describe('fieldUpdate', () => {
  it('меняет тип, остальное берётся из текущих данных', () => {
    expect(fieldUpdate(bodyField, { type: 'int' })).toEqual({
      id: 'f', name: 'title', type: 'int', array: false, optional: false, header: '',
      from_path: false, from_header: false, from_body: true, from_query: false,
      version: '', choices: [],
    })
  })

  it('источники меняются флагами; пустой dto_id уходит без поля', () => {
    const query = fieldUpdate(bodyField, { from_body: false, from_query: true, from_header: false })
    expect(query).toMatchObject({ from_body: false, from_query: true })
    expect(query.dto_id).toBeUndefined()
    expect(fieldUpdate({ ...bodyField, dto_id: 'd' }, {}).dto_id).toBe('d')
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
    expect(serviceUpdate(d, { name: 'store' })).toEqual({ id: 'svc', name: 'store', template: 'go', version: '', choices: [] })
  })

  it('смена набора черновика сохраняет имя', () => {
    const d = { id: 'svc', name: '', template: 'go' } as TreeService
    expect(serviceUpdate(d, { template: 'maker' })).toEqual({ id: 'svc', name: '', template: 'maker', version: '', choices: [] })
  })
})

describe('attributeUpdate: EK (FAQ 4, 13)', () => {
  const ek: TreeAttribute = { ...column, name_db: 'user_id', type: 'ek', ek_service: 'user-service', ek_table: 'user', ek_column: 'id', ek_type: 'int', default: '0' }

  it('выбор таблицы шлёт type ek, ek_service и ek_table', () => {
    const body = attributeUpdate(column, { type: 'ek', ek_service: 'user-service', ek_table: 'user', name_db: 'user_id' })
    expect(body).toMatchObject({ type: 'ek', ek_service: 'user-service', ek_table: 'user', fk_table: '' })
  })

  it('смена ek на другой тип очищает ссылку', () => {
    expect(attributeUpdate(ek, { type: 'int' })).toMatchObject({ ek_service: '', ek_table: '' })
  })

  it('смена fk на ek очищает FK-таблицу, а ссылка EK не попадает в FK', () => {
    const fk: TreeAttribute = { ...column, type: 'fk', fk_table: 'post', fk_column: 'id', fk_type: 'int' }
    expect(attributeUpdate(fk, { type: 'ek', ek_service: 'user-service', ek_table: 'user' })).toMatchObject({ fk_table: '', ek_table: 'user' })
  })

  it('без смены цели ссылка сохраняется, по умолчанию сверяется с типом цели', () => {
    expect(attributeUpdate(ek, { nullable: true })).toMatchObject({ ek_service: 'user-service', ek_table: 'user', default: '0' })
    expect(attributeUpdate(ek, { type: 'string' }).default).toBe('')
    expect(attributeUpdate(ek, { type: 'int', nullable: true }).default).toBe('0')
  })
})
