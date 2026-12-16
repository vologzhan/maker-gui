import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeDtoFile, TreeField, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import { fieldUpdate } from './requests'
import FieldTable from './FieldTable.svelte'

function field(over: Partial<TreeField>): TreeField {
  return { source_id: null, id: 'fld', name: 'user_id', saved_name: '', type: 'int', array: false, optional: false, header: '', draft: false, errors: [],
    from_path: false, from_header: false, from_body: true, from_query: false, dto_id: null, ...over }
}

function dtoNode(section: 'request' | 'response', fields: TreeField[]): TreeNode {
  const dto = { source_id: null, id: 'dto', saved_name: '', name: 'UserCreate', fields, draft: false, errors: [] }
  const file: TreeDtoFile = { id: 'file', saved_name: '', name: 'user', dtos: [dto], draft: false, errors: [] }
  const svc: TreeService = { clients: [], has_clients: false, id: 'svc', name: 'svc', saved_name: '', template: 'maker', has_entities: false, has_api: true, fixed: true,
    draft: false, errors: [], has_migrations: false, has_docker: false, migration: null, entities: [], controllers: [],
    requests: section === 'request' ? [file] : [], responses: section === 'response' ? [file] : [] }
  const node = flatten(buildTree({ templates: [], field_types: ['int', 'object'], column_types: [], services: [svc] })).find((n) => n.id === 'dto')
  if (!node) throw new Error('нет узла dto')
  return node
}

const render_ = (node: TreeNode) => render(FieldTable, { props: { node } }).body

describe('FieldTable', () => {
  it('у Response нет столбца и флагов источников', () => {
    const html = render_(dtoNode('response', [field({})]))
    expect(html).not.toContain('>Source<')
    expect(html).not.toContain('aria-label="path"')
  })

  it('у Request столбец источников с четырьмя флагами', () => {
    const html = render_(dtoNode('request', [field({})]))
    expect(html).toContain('>Source<')
    for (const label of ['path', 'header', 'body', 'query']) expect(html).toContain(`>${label}</span>`)
  })

  it('поле имени заголовка видно только при отмеченном header и подсказано из имени поля', () => {
    const off = render_(dtoNode('request', [field({ from_header: false })]))
    expect(off).not.toContain('aria-label="Header"')
    const on = render_(dtoNode('request', [field({ from_header: true, from_body: false })]))
    expect(on).toContain('aria-label="Header"')
    expect(on).toContain('placeholder="User-Id"')
  })

  it('отметка header и значение заголовка уходят в запрос вместе', () => {
    const body = fieldUpdate(field({ from_body: true }), { from_header: true, header: 'User-Id' })
    expect(body).toMatchObject({ from_header: true, header: 'User-Id', from_body: true })
  })

  it('object — второй select с Dto и переход; без Dto переход недоступен с причиной', () => {
    const chosen = render_(dtoNode('request', [field({ type: 'object', dto_id: 'dto' })]))
    expect(chosen).toContain('aria-label="Dto"')
    expect(chosen).toContain('Go to Dto')
    const empty = render_(dtoNode('request', [field({ type: 'object', dto_id: null })]))
    expect(empty).toContain('Dto not selected')
    const scalar = render_(dtoNode('request', [field({ type: 'int' })]))
    expect(scalar).not.toContain('aria-label="Dto"')
  })

  it('выбор пустого Dto отправляет null, чтобы бэкенд сбросил связь', () => {
    const body = fieldUpdate(field({ type: 'object', dto_id: 'dto' }), { dto_id: '' })
    expect(JSON.parse(JSON.stringify(body))).not.toHaveProperty('dto_id')
  })
})
