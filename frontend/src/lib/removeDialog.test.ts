import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeDto, TreeGet, TreeService } from '../api/response/tree'
import { columnRemoveDialog, dtoRemoveDialog, fieldRemoveDialog, removeDialog, removedParts } from './removeDialog'
import { buildTree, flatten, type TreeNode } from './tree'

const svc: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_controllers: true,
  has_fields: true, fixed: false,
  entities: [{ draft: false, errors: [], id: 'ent', name: 'user', attributes: [], m2m: false, relations: [] }],
  controllers: [{ draft: false, errors: [], id: 'ctl', name: 'item', path: '/api/item', dtos: [],
    endpoints: [{ id: 'ep', name: 'list', method: 'GET', path: '', full_path: '/api/item', draft: false, errors: [], request: [], response: [] }],
  }],
}
const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }

function nodeOf(kind: TreeNode['kind']): TreeNode {
  const node = flatten(buildTree(data)).find((n) => n.kind === kind)
  if (!node) throw new Error(`нет узла ${kind}`)
  return node
}

function nodeIn(service: TreeService, kind: TreeNode['kind']): TreeNode {
  const node = flatten(buildTree({ ...data, services: [service] })).find((n) => n.kind === kind)
  if (!node) throw new Error(`нет узла ${kind}`)
  return node
}

const endpoint = (name: string, request: TreeField[] = [], response: TreeField[] = []): TreeEndpoint =>
  ({ id: name, name, method: 'GET', path: '', full_path: '', draft: false, errors: [], request, response })

const controller = (name: string, endpoints: TreeEndpoint[], dtos: TreeDto[] = []): TreeController =>
  ({ id: name, name, path: '', dtos, endpoints, draft: false, errors: [] })

const table = (name: string, attributes: TreeAttribute[] = []): TreeEntity =>
  ({ id: name, name, attributes, m2m: false, relations: [], draft: false, errors: [] })

const attr = (name: string, extra: Partial<TreeAttribute> = {}): TreeAttribute => ({
  id: name, name_db: name, default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
  draft: false, type: 'int', length: 0, unique: false, link: false, pk_row: false, errors: [], ...extra,
})

const field = (name: string): TreeField => ({ id: name, name, type: 'string', array: false, optional: false, source: '', draft: false, errors: [] })

const dto = (name: string, fields: TreeField[] = []): TreeDto => ({ id: name, name, fields, draft: false, errors: [] })

const empty: TreeService = { ...svc, entities: [], controllers: [] }

describe('removeDialog', () => {
  it('сервис: требует ввод имени, состав по видам (FAQ 8, 12)', () => {
    const dlg = removeDialog(nodeOf('service'))
    expect(dlg.requireName).toBe('maker-gui')
    expect(dlg.title).toContain('Delete service')
    expect(dlg.text).toBe('This will also delete: 1 controller, 1 endpoint, 1 table.')
  })

  it('сервис с незаписанным именем: подтверждение по имени на диске', () => {
    for (const name of ['', 'Bad name']) {
      const tree = buildTree({ ...data, services: [{ ...svc, name, saved_name: 'maker-gui', draft: true }] })
      const dlg = removeDialog(tree[0].children[0])
      expect(dlg.requireName).toBe('maker-gui')
      expect(dlg.title).toBe('Delete service "maker-gui"?')
    }
  })

  it('незаписанный сервис без имени: ввод имени не нужен', () => {
    const tree = buildTree({ ...data, services: [{ ...svc, name: '', draft: true }] })
    expect(removeDialog(tree[0].children[0]).requireName).toBeNull()
  })

  it('контроллер: состав — endpoint (FAQ 12, 14)', () => {
    const dlg = removeDialog(nodeOf('controller'))
    expect(dlg.title).toContain('Delete controller')
    expect(dlg.text).toBe('This will also delete: 1 endpoint.')
    expect(dlg.requireName).toBeNull()
  })

  it('endpoint и таблица: свой заголовок, без ввода имени', () => {
    expect(removeDialog(nodeOf('endpoint')).title).toContain('Delete endpoint')
    expect(removeDialog(nodeOf('entity')).title).toContain('Delete table')
    expect(removeDialog(nodeOf('entity')).requireName).toBeNull()
  })

  it('колонка, поле и тип DTO: заголовок с именем (FAQ 7)', () => {
    expect(columnRemoveDialog('title').title).toBe('Delete column "title"?')
    expect(fieldRemoveDialog('query').title).toBe('Delete field "query"?')
    expect(dtoRemoveDialog('tag', ['a', 'b'])).toMatchObject({ title: 'Delete dto type "tag"?', requireName: null })
    expect(columnRemoveDialog('title').text).toBe('The column will be deleted.')
    expect(fieldRemoveDialog('query').text).toBe('The field will be deleted.')
  })

  it('тип DTO: фраза со своим числом полей, без полей — только заголовок фразы', () => {
    expect(dtoRemoveDialog('tag', ['a', 'b']).text).toBe('The dto type and its 2 fields will be deleted.')
    expect(dtoRemoveDialog('tag', ['a']).text).toBe('The dto type and its 1 field will be deleted.')
    expect(dtoRemoveDialog('tag', []).text).toBe('The dto type will be deleted.')
    expect(dtoRemoveDialog('tag', []).parts).toEqual([])
  })
})

describe('removedParts: состав удаляемого по узлу', () => {
  it('сервис: контроллеры, endpoint и таблицы по видам (FAQ 12)', () => {
    const big: TreeService = {
      ...svc,
      controllers: [controller('item', [endpoint('list'), endpoint('get')]), controller('tag', [endpoint('a'), endpoint('b'), endpoint('c')])],
      entities: [table('user'), table('post'), table('tag')],
    }
    const dlg = removeDialog(nodeIn(big, 'service'))
    expect(dlg.text).toBe('This will also delete: 2 controllers, 5 endpoints, 3 tables.')
    expect(removedParts(nodeIn(big, 'service')).map((p) => [p.kind, p.names.length])).toEqual([
      ['controller', 2],
      ['endpoint', 5],
      ['entity', 3],
    ])
  })

  it('пустой сервис: состава нет, фраза — только о самом сервисе', () => {
    const node = nodeIn(empty, 'service')
    expect(removedParts(node)).toEqual([])
    expect(removeDialog(node).text).toBe('The service will be deleted.')
  })

  it('контроллер: endpoint и DTO', () => {
    const node = nodeIn({ ...svc, controllers: [controller('item', [endpoint('list')], [dto('tag')])] }, 'controller')
    expect(removeDialog(node).text).toBe('This will also delete: 1 endpoint, 1 dto type.')
  })

  it('endpoint: поля запроса и ответа', () => {
    const node = nodeIn({ ...svc, controllers: [controller('item', [endpoint('list', [field('q')], [field('a'), field('b')])])] }, 'endpoint')
    expect(removeDialog(node).text).toBe('This will also delete: 3 fields.')
  })

  it('таблица: колонки; выключенная строка PK связки в состав не входит', () => {
    const m2m = table('post_tag', [attr('id', { pk_row: true, primary_key: true }), attr('post_id'), attr('tag_id')])
    const off = table('post_tag', [attr('id', { pk_row: true, primary_key: false }), attr('post_id'), attr('tag_id')])
    expect(removeDialog(nodeIn({ ...svc, entities: [m2m] }, 'entity')).text).toBe('The table and its 3 columns will be deleted.')
    expect(removeDialog(nodeIn({ ...svc, entities: [off] }, 'entity')).text).toBe('The table and its 2 columns will be deleted.')
    expect(removedParts(nodeIn({ ...svc, entities: [off] }, 'entity'))).toEqual([{ kind: 'column', names: ['post_id', 'tag_id'] }])
  })

  it('таблица без колонок: только фраза о самой таблице', () => {
    expect(removeDialog(nodeIn({ ...svc, entities: [table('user')] }, 'entity')).text).toBe('The table will be deleted.')
  })
})
