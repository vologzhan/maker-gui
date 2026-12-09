import { describe, expect, it } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'
import { buildTree, flatten, type TreeNode } from './tree'
import { navigate, visibleNodes } from './keys'

function service(): TreeService {
  return { default_name: false, has_migrations: false, migration: null,
    id: 's', name: 'svc', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: false, route_paths: true, shared_types: true, fixed: true, entities: [],
    controllers: [
      { default_name: false, id: 'c1', name: 'a', path: '/a', dtos: [], endpoints: [
        { default_name: false, id: 'e1', name: 'one', method: 'Get', path: '/', full_path: '/a', draft: false, missing: [], request: [], response: [] },
      ] },
      { default_name: false, id: 'c2', name: 'b', path: '/b', dtos: [], endpoints: [] },
    ],
  }
}

const data: TreeGet = { templates: ['maker'], field_types: [], column_types: [], services: [service()] }

function find(roots: TreeNode[], name: string): TreeNode {
  const hit = flatten(roots).find((n) => n.name === name)
  if (!hit) throw new Error(name)
  return hit
}

/** Раскрыты все узлы из списка имён. */
function expandedBy(names: string[]) {
  const set = new Set(names)
  return (n: TreeNode) => set.has(n.name)
}

describe('visibleNodes', () => {
  it('скрывает детей свёрнутых узлов', () => {
    const roots = buildTree(data)
    const names = visibleNodes(roots, () => false).map((n) => n.name)
    expect(names).toEqual(['svc'])
  })

  it('показывает детей раскрытых узлов в порядке дерева', () => {
    const roots = buildTree(data)
    const names = visibleNodes(roots, expandedBy(['svc', 'Контроллеры', 'a'])).map((n) => n.name)
    expect(names).toEqual(['svc', 'Контроллеры', 'a', 'one', 'b'])
  })
})

describe('navigate', () => {
  it('вниз с последнего ребёнка раскрытого узла переходит к следующему соседу родителя', () => {
    const roots = buildTree(data)
    const isExpanded = expandedBy(['svc', 'Контроллеры', 'a'])
    const last = find(roots, 'one')
    const action = navigate(roots, last, 'ArrowDown', isExpanded)
    expect(action).toEqual({ type: 'select', node: find(roots, 'b') })
  })

  it('вверх с первого видимого узла остаётся на нём', () => {
    const roots = buildTree(data)
    const svc = find(roots, 'svc')
    expect(navigate(roots, svc, 'ArrowUp', () => false)).toEqual({ type: 'select', node: svc })
  })

  it('влево на свёрнутом узле переходит к родителю', () => {
    const roots = buildTree(data)
    const collapsedA = find(roots, 'a')
    const action = navigate(roots, collapsedA, 'ArrowLeft', expandedBy(['svc', 'Контроллеры']))
    expect(action).toEqual({ type: 'select', node: find(roots, 'Контроллеры') })
  })

  it('влево на раскрытом узле сворачивает его', () => {
    const roots = buildTree(data)
    const a = find(roots, 'a')
    expect(navigate(roots, a, 'ArrowLeft', expandedBy(['a']))).toEqual({ type: 'collapse', node: a })
  })

  it('вправо на свёрнутом узле с детьми раскрывает его, на раскрытом — к первому ребёнку', () => {
    const roots = buildTree(data)
    const a = find(roots, 'a')
    expect(navigate(roots, a, 'ArrowRight', () => false)).toEqual({ type: 'expand', node: a })
    expect(navigate(roots, a, 'ArrowRight', expandedBy(['a']))).toEqual({ type: 'select', node: find(roots, 'one') })
  })

  it('без выбора вниз выбирает первый видимый узел', () => {
    const roots = buildTree(data)
    expect(navigate(roots, null, 'ArrowDown', () => false)).toEqual({ type: 'select', node: find(roots, 'svc') })
  })
})
