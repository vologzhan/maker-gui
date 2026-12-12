import { describe, expect, it } from 'vitest'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeRelation, TreeService } from '../api/response/tree'
import { nodeIssue, worst } from './issues'
import { buildTree, flatten, type TreeNode } from './tree'

const attr = (over: Partial<TreeAttribute> = {}): TreeAttribute => ({
  id: 'a', name_db: 'title', default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
  draft: false, missing: [], type: 'string', length: 0, error: '', default_name: false, unique: false, link: false, pk_row: false, ...over,
})
const relation = (over: Partial<TreeRelation> = {}): TreeRelation => ({
  id: 'r', name: 'Tags', kind: 'has-many', table: 'tag', join_from: 'id', join_to: 'x', placeholder: '', warn: '', missing: [], ...over,
})
const entity = (over: Partial<TreeEntity> = {}): TreeEntity => ({ id: 'e', name: 'product', attributes: [attr()], m2m: false, relations: [], ...over })
const endpoint = (over: Partial<TreeEndpoint> = {}): TreeEndpoint => ({
  id: 'ep', name: 'list', method: 'get', path: '', full_path: '', draft: false, missing: [], request: [], response: [], ...over,
})
const controller = (over: Partial<TreeController> = {}): TreeController => ({ id: 'c', name: 'item', path: '/api/item', dtos: [], endpoints: [endpoint()], ...over })

function tree(entities: TreeEntity[], controllers: TreeController[], over: Partial<TreeService> = {}): TreeNode[] {
  const svc: TreeService = { has_migrations: false, has_docker: false, migration: null, id: 's', name: 'shop', template: 'go',
    has_entities: true, has_controllers: true, has_fields: false, fixed: false, entities, controllers, ...over }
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
    const nodes = tree([entity({ attributes: [attr({ missing: ['type'] })] })], [controller()])
    expect(nodeIssue(byKind(nodes, 'entity')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'entities')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'service')[0])).toBe('error')
    expect(nodeIssue(byKind(nodes, 'controllers')[0])).toBe(null)
  })

  it('«change me» у связи — предупреждение и у родителей', () => {
    const nodes = tree([entity({ relations: [relation({ warn: 'self' })] })], [])
    expect(nodeIssue(byKind(nodes, 'entity')[0])).toBe('warning')
    expect(nodeIssue(byKind(nodes, 'service')[0])).toBe('warning')
  })

  it('у родителя ошибка одного ребёнка и предупреждение другого — красный', () => {
    const nodes = tree([entity({ id: 'e1', relations: [relation({ warn: 'self' })] }), entity({ id: 'e2', name: 'tag', attributes: [attr({ error: 'xx' })] })], [])
    expect(nodeIssue(byKind(nodes, 'entities')[0])).toBe('error')
  })

  it('на самом элементе ошибка и предупреждение — красный', () => {
    const nodes = tree([entity({ attributes: [attr({ missing: ['type'] })], relations: [relation({ warn: 'self' })] })], [])
    expect(nodeIssue(byKind(nodes, 'entity')[0])).toBe('error')
  })

  it('endpoint с незаполненным полем — ошибка у endpoint, контроллера и выше', () => {
    const nodes = tree([], [controller({ endpoints: [endpoint({ missing: ['method'] })] })])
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
    const nodes = tree([], [], { has_migrations: true, migration: { name: 'm', up: 'x', down: 'y' } })
    expect(nodeIssue(byKind(nodes, 'service')[0])).toBe('warning')
    expect(nodeIssue(byKind(nodes, 'services')[0])).toBe('warning')
  })

  it('внешняя ошибка сервиса (миграция или docker) побеждает жёлтый миграции', () => {
    const nodes = tree([], [], { has_migrations: true, migration: { name: 'm', up: 'x', down: 'y' } })
    const svc = byKind(nodes, 'service')[0]
    const failed = (n: TreeNode) => (n.key === svc.key ? 'error' : null)
    expect(nodeIssue(svc, failed)).toBe('error')
    expect(nodeIssue(byKind(nodes, 'services')[0], failed)).toBe('error')
  })
})
