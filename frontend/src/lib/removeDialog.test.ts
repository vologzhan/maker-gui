import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeDto, TreeDtoFile, TreeEndpoint, TreeEntity, TreeField, TreeGet, TreeService } from '../api/response/tree'
import { columnRemoveDialog, dtoRemoveDialog, fieldRemoveDialog, removeDialog, removedParts } from './removeDialog'
import { buildTree, flatten, type TreeNode } from './tree'

const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_api: true, fixed: false,
  entities: [{ draft: false, errors: [], id: 'ent', saved_name: '', name: 'user', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }],
  controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item',
    endpoints: [{ retries: null, source_id: null, timeout_ms: null, id: 'ep', saved_name: '', name: 'list', method: 'GET', path: '', full_path: '/api/item', draft: false, errors: [], request_id: null, response_id: null }],
  }],
  requests: [], responses: [],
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

const endpoint = (name: string): TreeEndpoint =>
  ({ retries: null, source_id: null, timeout_ms: null, id: name, saved_name: '', name, method: 'GET', path: '', full_path: '', draft: false, errors: [], request_id: null, response_id: null })

const controller = (name: string, endpoints: TreeEndpoint[]): TreeController =>
  ({ id: name, saved_name: '', name, path: '', endpoints, draft: false, errors: [] })

const table = (name: string, attributes: TreeAttribute[] = []): TreeEntity =>
  ({ id: name, saved_name: '', name, attributes, m2m: false, link_columns: [], link_tables: [], relations: [], draft: false, errors: [] })

const attr = (name: string, extra: Partial<TreeAttribute> = {}): TreeAttribute => ({ ek_service: '', ek_table: '', ek_column: '', ek_type: '', 
  id: name, saved_name: '', saved_type: '', name_db: name, default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
  draft: false, type: 'int', length: 0, unique: false, link: false, pk_row: false, errors: [], ...extra,
})

const field = (name: string): TreeField => ({ source_id: null, id: name, saved_name: '', name, type: 'string', array: false, optional: false, header: '', draft: false, errors: [],
  from_path: false, from_header: false, from_body: false, from_query: false, dto_id: null })

const dto = (name: string, fields: TreeField[] = []): TreeDto => ({ source_id: null, id: name, saved_name: '', name, fields, draft: false, errors: [] })

const dtoFile = (name: string, dtos: TreeDto[] = []): TreeDtoFile => ({ id: name, saved_name: '', name, dtos, draft: false, errors: [] })

const empty: TreeService = { ...svc, entities: [], controllers: [] }

describe('removeDialog', () => {
  it('сервис: требует ввод имени, состав по видам (FAQ 8, 12)', () => {
    const dlg = removeDialog(nodeOf('service'))
    expect(dlg.requireName).toBe('maker-gui')
    expect(dlg.title).toContain('Delete service')
    expect(dlg.text).toBe('This will also delete:')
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
    expect(dlg.text).toBe('This will also delete:')
    expect(dlg.requireName).toBeNull()
  })

  it('endpoint и таблица: свой заголовок, без ввода имени; endpoint без состава', () => {
    expect(removeDialog(nodeOf('endpoint')).title).toContain('Delete endpoint')
    expect(removeDialog(nodeOf('endpoint')).text).toBe('The endpoint will be deleted.')
    expect(removeDialog(nodeOf('entity')).title).toContain('Delete table')
    expect(removeDialog(nodeOf('entity')).requireName).toBeNull()
  })

  it('файл: заголовок с именем, состав — его Dto', () => {
    const withDto = { ...svc, requests: [dtoFile('user_profile', [dto('UserCreate')])] }
    const node = nodeIn(withDto, 'dtoFile')
    expect(removeDialog(node).title).toBe('Delete file "user_profile"?')
    expect(removeDialog(node).parts).toEqual([{ kind: 'dto', names: ['UserCreate'] }])
  })

  it('колонка, поле и Dto: заголовок с именем (FAQ 7)', () => {
    expect(columnRemoveDialog(attr('title')).title).toBe('Delete column "title"?')
    expect(fieldRemoveDialog(field('query')).title).toBe('Delete field "query"?')
    expect(dtoRemoveDialog(dto('tag', [field('a'), field('b')]))).toMatchObject({ title: 'Delete Dto "tag"?', requireName: null })
    expect(columnRemoveDialog(attr('title')).text).toBe('The column will be deleted.')
    expect(fieldRemoveDialog(field('query')).text).toBe('The field will be deleted.')
  })

  it('Dto: состав — поля, без полей — фраза только о самом Dto', () => {
    expect(dtoRemoveDialog(dto('tag', [field('a'), field('b')])).text).toBe('This will also delete:')
    expect(dtoRemoveDialog(dto('tag', [field('a'), field('b')])).parts).toEqual([{ kind: 'field', names: ['a', 'b'] }])
    expect(dtoRemoveDialog(dto('tag')).text).toBe('The Dto will be deleted.')
    expect(dtoRemoveDialog(dto('tag')).parts).toEqual([])
  })
})

describe('имя стёрто или изменено в черновике — в окне имя на диске', () => {
  const erased = { name: '', saved_name: 'old' }

  it('колонка, поле и Dto', () => {
    expect(columnRemoveDialog(attr('', { saved_name: 'title' })).title).toBe('Delete column "title"?')
    expect(fieldRemoveDialog({ ...field(''), saved_name: 'query' }).title).toBe('Delete field "query"?')
    expect(dtoRemoveDialog({ ...dto(''), ...erased }).title).toBe('Delete Dto "old"?')
  })

  it('таблица, контроллер, endpoint и состав удаляемого', () => {
    const ctl = { ...controller('', [{ ...endpoint(''), saved_name: 'list' }]), ...erased }
    const shop = { ...svc, entities: [{ ...table('', [attr('', { saved_name: 'title' })]), ...erased }], controllers: [ctl] }
    expect(removeDialog(nodeIn(shop, 'entity')).title).toBe('Delete table "old"?')
    expect(removeDialog(nodeIn(shop, 'service')).parts).toEqual([
      { kind: 'controller', names: ['old'] },
      { kind: 'endpoint', names: ['list'] },
      { kind: 'entity', names: ['old'] },
    ])
    expect(removeDialog(nodeIn(shop, 'controller')).title).toBe('Delete controller "old"?')
    expect(removeDialog(nodeIn(shop, 'endpoint')).title).toBe('Delete endpoint "list"?')
  })

  it('незаписанное без имени — заголовок без пустых кавычек', () => {
    expect(columnRemoveDialog(attr('')).title).toBe('Delete column?')
  })
})

describe('removedParts: состав удаляемого по узлу', () => {
  it('сервис: контроллеры, endpoint, таблицы и файлы Request и Response (FAQ 12)', () => {
    const big: TreeService = {
      ...svc,
      controllers: [controller('item', [endpoint('list'), endpoint('get')]), controller('tag', [endpoint('a'), endpoint('b'), endpoint('c')])],
      entities: [table('user'), table('post'), table('tag')],
      requests: [dtoFile('a', [dto('A1')])],
      responses: [dtoFile('b'), dtoFile('c')],
    }
    const dlg = removeDialog(nodeIn(big, 'service'))
    expect(dlg.text).toBe('This will also delete:')
    expect(removedParts(nodeIn(big, 'service')).map((p) => [p.kind, p.names.length])).toEqual([
      ['controller', 2],
      ['endpoint', 5],
      ['entity', 3],
      ['file', 3],
    ])
  })

  it('пустой сервис: состава нет, фраза — только о самом сервисе', () => {
    const node = nodeIn(empty, 'service')
    expect(removedParts(node)).toEqual([])
    expect(removeDialog(node).text).toBe('The service will be deleted.')
  })

  it('контроллер: только endpoint, Dto к нему не относятся', () => {
    const node = nodeIn({ ...svc, controllers: [controller('item', [endpoint('list')])] }, 'controller')
    expect(removeDialog(node).parts).toEqual([{ kind: 'endpoint', names: ['list'] }])
  })

  it('таблица: ни фразы, ни состава — только заголовок', () => {
    const dlg = removeDialog(nodeIn({ ...svc, entities: [table('user', [attr('id'), attr('title')])] }, 'entity'))
    expect(dlg).toMatchObject({ title: 'Delete table "user"?', text: '', parts: [] })
  })
})
