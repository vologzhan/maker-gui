import { describe, expect, it } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'
import { buildTree, flatten, type TreeNode } from './tree'
import { navigate, visibleNodes } from './keys'

function service(): TreeService {
  return { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 's', name: 'svc', template: 'maker', has_entities: false, has_api: true, requests: [], responses: [],
    fixed: true, entities: [],
    controllers: [
      { draft: false, errors: [], id: 'c1', saved_name: '', name: 'a', path: '/a', endpoints: [
        { retries: null, source_id: null, timeout_ms: null, id: 'e1', saved_name: '', name: 'one', method: 'Get', path: '/', full_path: '/a', draft: false, errors: [], request_id: null, response_id: null },
      ] },
      { draft: false, errors: [], id: 'c2', saved_name: '', name: 'b', path: '/b', endpoints: [] },
    ],
  }
}

const data: TreeGet = { templates: ['maker'], field_types: [], column_types: [], services: [service()] }

function find(roots: TreeNode[], name: string): TreeNode {
  const hit = flatten(roots).find((n) => n.name === name)
  if (!hit) throw new Error(name)
  return hit
}

function expandedBy(names: string[]) {
  const set = new Set(names)
  return (n: TreeNode) => set.has(n.name)
}

describe('visibleNodes', () => {
  it('скрывает детей свёрнутых узлов', () => {
    const roots = buildTree(data)[0].children
    const names = visibleNodes(roots, () => false).map((n) => n.name)
    expect(names).toEqual(['svc'])
  })

  it('показывает детей раскрытых узлов в порядке дерева', () => {
    const roots = buildTree(data)[0].children
    const names = visibleNodes(roots, expandedBy(['svc', 'API', 'Controllers', 'a'])).map((n) => n.name)
    expect(names).toEqual(['svc', 'API', 'Controllers', 'a', 'one', 'b', 'Requests', 'Responses'])
  })
})

describe('navigate', () => {
  it('вниз с последнего ребёнка раскрытого узла переходит к следующему соседу родителя', () => {
    const roots = buildTree(data)[0].children
    const isExpanded = expandedBy(['svc', 'API', 'Controllers', 'a'])
    const last = find(roots, 'one')
    const action = navigate(roots, last, 'ArrowDown', isExpanded)
    expect(action).toEqual({ type: 'select', node: find(roots, 'b') })
  })

  it('вверх с первого видимого узла остаётся на нём', () => {
    const roots = buildTree(data)[0].children
    const svc = find(roots, 'svc')
    expect(navigate(roots, svc, 'ArrowUp', () => false)).toEqual({ type: 'select', node: svc })
  })

  it('влево на свёрнутом узле переходит к родителю', () => {
    const roots = buildTree(data)[0].children
    const collapsedA = find(roots, 'a')
    const action = navigate(roots, collapsedA, 'ArrowLeft', expandedBy(['svc', 'Controllers']))
    expect(action).toEqual({ type: 'select', node: find(roots, 'Controllers') })
  })

  it('влево на раскрытом узле сворачивает его', () => {
    const roots = buildTree(data)[0].children
    const a = find(roots, 'a')
    expect(navigate(roots, a, 'ArrowLeft', expandedBy(['a']))).toEqual({ type: 'collapse', node: a })
  })

  it('вправо на свёрнутом узле с детьми раскрывает его, на раскрытом — к первому ребёнку', () => {
    const roots = buildTree(data)[0].children
    const a = find(roots, 'a')
    expect(navigate(roots, a, 'ArrowRight', () => false)).toEqual({ type: 'expand', node: a })
    expect(navigate(roots, a, 'ArrowRight', expandedBy(['a']))).toEqual({ type: 'select', node: find(roots, 'one') })
  })

  it('без выбора вниз выбирает первый видимый узел', () => {
    const roots = buildTree(data)[0].children
    expect(navigate(roots, null, 'ArrowDown', () => false)).toEqual({ type: 'select', node: find(roots, 'svc') })
  })
})
