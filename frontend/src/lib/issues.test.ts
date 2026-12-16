import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeDto, TreeDtoFile, TreeEndpoint, TreeEntity, TreeRelation, TreeService } from '../api/response/tree'
import { nodeIssue, worst } from './issues'
import { buildTree, flatten, type TreeNode } from './tree'

const attr = (over: Partial<TreeAttribute> = {}): TreeAttribute => ({ ek_service: '', ek_table: '', ek_column: '', ek_type: '', 
  id: 'a', saved_name: '', saved_type: '', name_db: 'title', default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
  draft: false, errors: [], type: 'string', length: 0, unique: false, link: false, pk_row: false, ...over,
})
const relation = (over: Partial<TreeRelation> = {}): TreeRelation => ({
  id: 'r', name: 'Tags', kind: 'has-many', table: 'tag', join_from: 'id', join_to: 'x', placeholder: '', warn: '', errors: [], ...over,
})
const entity = (over: Partial<TreeEntity> = {}): TreeEntity => ({ draft: false, errors: [], id: 'e', saved_name: '', name: 'product', attributes: [attr()], m2m: false, link_columns: [], link_tables: [], relations: [], ...over })
const endpoint = (over: Partial<TreeEndpoint> = {}): TreeEndpoint => ({ retries: null, source_id: null, timeout_ms: null, 
  id: 'ep', saved_name: '', name: 'list', method: 'get', path: '', full_path: '', draft: false, errors: [], request_id: null, response_id: null, ...over,
})
const controller = (over: Partial<TreeController> = {}): TreeController => ({ draft: false, errors: [], id: 'c', saved_name: '', name: 'item', path: '/api/item', endpoints: [endpoint()], ...over })
const dto = (over: Partial<TreeDto> = {}): TreeDto => ({ source_id: null, id: 'd', saved_name: '', name: 'tag', fields: [], draft: false, errors: [], ...over })
const dtoFile = (over: Partial<TreeDtoFile> = {}): TreeDtoFile => ({ id: 'f', saved_name: '', name: 'item', dtos: [dto()], draft: false, errors: [], ...over })

function tree(entities: TreeEntity[], controllers: TreeController[], over: Partial<TreeService> = {}): TreeNode[] {
  const svc: TreeService = { has_clients: false, clients: [], draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null, id: 's', name: 'shop', template: 'go',
    has_entities: true, has_api: true, fixed: false, entities, controllers, requests: [], responses: [], ...over }
  return flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] }))
}
const byKind = (nodes: TreeNode[], kind: string) => nodes.filter((n) => n.kind === kind)

describe('worst: красный побеждает жёлтый', () => {
  it('error > warning > нет', () => {
    expect(worst('warning', 'error')).toBe('error')
    expect(worst(null, 'warning')).toBe('warning')
    expect(worst(null, null)).toBe(null)
  })
})

describe('nodeIssue: ошибки и предупреждения формы в дереве', () => {
  it('без ошибок — ничего', () => {
    for (const n of tree([entity()], [controller()])) expect(nodeIssue(n)).toBe(null)
  })

  it('незаполненная колонка — ошибка у таблицы, раздела и сервиса; контроллеры не задеты', () => {
    const nodes = tree([entity({ attributes: [attr({ errors: [{ confirm: false, name: 'type', message: 'required' }] })] })], [controller()])
    expect(nodeIssue(byKind(nodes, 'entity')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'entities')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'service')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'controllers')[0])).toBe(null)
  })

  it('errors самого узла и DTO-типа — ошибка (FAQ 5)', () => {
    const taken = [{ name: 'name', confirm: false, message: "table 'product' already exists" }]
    expect(nodeIssue(byKind(tree([entity({ errors: taken })], []), 'entity')[0])).toBe('error')
    expect(nodeIssue(byKind(tree([], [controller({ errors: taken })]), 'controller')[0])).toBe('error')
    expect(nodeIssue(byKind(tree([], [], { requests: [dtoFile({ dtos: [dto({ draft: true, errors: taken })] })] }), 'dto')[0])).toBe('error')
    expect(nodeIssue(byKind(tree([], [], { errors: taken }), 'service')[0])).toBe('error')
    expect(nodeIssue(byKind(tree([entity({ relations: [relation({ errors: [{ confirm: false, name: 'name', message: 'required' }] })] })], []), 'entity')[0])).toBe('error')
  })

  it('«change me» у связи — предупреждение и у родителей', () => {
    const nodes = tree([entity({ relations: [relation({ warn: 'self' })] })], [])
    expect(nodeIssue(byKind(nodes, 'entity')[0])).toBe('warning')
    expect(nodeIssue(byKind(nodes, 'service')[0])).toBe('warning')
  })

  it('у родителя ошибка одного ребёнка и предупреждение другого — красный', () => {
    const nodes = tree([entity({ id: 'e1', relations: [relation({ warn: 'self' })] }), entity({ id: 'e2', name: 'tag', attributes: [attr({ errors: [{ confirm: false, name: 'type', message: 'xx' }] })] })], [])
    expect(nodeIssue(byKind(nodes, 'entities')[0])).toBe('error')
  })

  it('на самом элементе ошибка и предупреждение — красный', () => {
    const nodes = tree([entity({ attributes: [attr({ errors: [{ confirm: false, name: 'type', message: 'required' }] })], relations: [relation({ warn: 'self' })] })], [])
    expect(nodeIssue(byKind(nodes, 'entity')[0])).toBe('error')
  })

  it('Dto с незаполненным полем — ошибка у Dto, файла и раздела Request', () => {
    const bad = dto({ fields: [{ source_id: null, id: 'x', saved_name: '', name: 'a', type: '', array: false, optional: false, header: '', draft: true, errors: [{ confirm: false, name: 'type', message: 'required' }],
      from_path: false, from_header: false, from_body: false, from_query: false, dto_id: null }] })
    const nodes = tree([], [], { requests: [dtoFile({ dtos: [bad] })] })
    expect(nodeIssue(byKind(nodes, 'dto')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'dtoFile')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'dtoSection').find((n) => n.section === 'request')!)).toBe('error')
    expect(nodeIssue(byKind(nodes, 'dtoSection').find((n) => n.section === 'response')!)).toBe(null)
  })

  it('файл без имени — ошибка у файла', () => {
    expect(nodeIssue(byKind(tree([], [], { requests: [dtoFile({ name: '' })] }), 'dtoFile')[0])).toBe('error')
  })

  it('endpoint с незаполненным полем — ошибка у endpoint, контроллера и выше', () => {
    const nodes = tree([], [controller({ endpoints: [endpoint({ errors: [{ confirm: false, name: 'method', message: 'required' }] })] })])
    expect(nodeIssue(byKind(nodes, 'endpoint')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'controller')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'controllers')[0])).toBe('error')
  })

  it('пустой путь контроллера — ошибка', () => {
    expect(nodeIssue(byKind(tree([], [controller({ path: '' })]), 'controller')[0])).toBe('error')
  })

  it('живая ошибка поля на форме (ошибка сохранения) — ошибка у узла и родителей', () => {
    const nodes = tree([], [controller()])
    const ep = byKind(nodes, 'endpoint')[0]
    const live = (n: TreeNode) => (n.key === ep.key ? 'error' : null)
    expect(nodeIssue(ep, live)).toBe('error')
    expect(nodeIssue(byKind(nodes, 'service')[0], live)).toBe('error')
  })

  it('новая миграция — жёлтый у сервиса и корня', () => {
    const nodes = tree([], [], { draft: false, errors: [], has_migrations: true, migration: { name: 'm', up: 'x', down: 'y' } })
    expect(nodeIssue(byKind(nodes, 'service')[0])).toBe('warning')
    expect(nodeIssue(byKind(nodes, 'services')[0])).toBe('warning')
  })

  it('внешняя ошибка сервиса (миграция или docker) побеждает жёлтый миграции', () => {
    const nodes = tree([], [], { draft: false, errors: [], has_migrations: true, migration: { name: 'm', up: 'x', down: 'y' } })
    const svc = byKind(nodes, 'service')[0]
    const failed = (n: TreeNode) => (n.key === svc.key ? 'error' : null)
    expect(nodeIssue(svc, failed)).toBe('error')
    expect(nodeIssue(byKind(nodes, 'services')[0], failed)).toBe('error')
  })
})
