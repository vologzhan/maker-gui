import { describe, expect, it } from 'vitest'
import { dtoTarget, ekTableTarget, tableTarget } from './goTo'
import { linkTables } from './linkTables'
import type { TreeNode } from '../tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = []): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, saved_name: '', name, path: [], section: null, menu: 'item', draft: false, errors: [], parent: null, children, data: null } as TreeNode
}

describe('tableTarget: кнопка «Перейти к таблице» (TASK 1, №15)', () => {
  const section = node('entities', 'Tables', [node('entity', 'post'), node('entity', 'tag')])

  it('пустое имя — неактивна, причина «Таблица не выбрана»', () => {
    expect(tableTarget(section, '')).toEqual({ reason: 'Table not selected' })
  })

  it('нет такой таблицы в разделе — неактивна, причина «Таблица не найдена»', () => {
    expect(tableTarget(section, 'ghost')).toEqual({ reason: 'Table not found' })
    expect(tableTarget(null, 'post')).toEqual({ reason: 'Table not found' })
  })

  it('имя существующей таблицы раздела — переход с подписью «Перейти к таблице»', () => {
    expect(tableTarget(section, 'post')).toMatchObject({ label: 'Go to table', go: expect.any(Function) })
  })

  it('имя таблицы стёрто в черновике — ссылка находит её по имени на диске', () => {
    const erased = { ...node('entity', ''), data: { name: '', saved_name: 'post' } } as TreeNode
    expect(tableTarget(node('entities', 'Tables', [erased]), 'post')).toMatchObject({ label: 'Go to table' })
    expect(linkTables(node('entities', 'Tables', [erased]))).toEqual(['post'])
  })
})

describe('dtoTarget: переход к Dto из select endpoint (№21)', () => {
  it('без выбора — причина «Dto not selected», у неизвестного id — «Dto not found»', () => {
    const endpoint = node('endpoint', 'list')
    expect(dtoTarget(endpoint, null)).toEqual({ reason: 'Dto not selected' })
    expect(dtoTarget(endpoint, 'gone')).toEqual({ reason: 'Dto not found' })
  })
})

function withParents(nodes: TreeNode[], parent: TreeNode | null = null): TreeNode[] {
  for (const n of nodes) {
    n.parent = parent
    withParents(n.children, n)
  }
  return nodes
}

describe('ekTableTarget: переход к таблице EK в другом сервисе (TASK 1, №13)', () => {
  it('ведёт к таблице указанного сервиса', () => {
    const roots = withParents([node('services', 'root', [node('service', 'user-service', [node('entities', 'user-service', [node('entity', 'user')])])])])
    const target = ekTableTarget(roots, 'user-service', 'user')
    expect(target).toMatchObject({ label: 'Go to table' })
    expect(target).not.toHaveProperty('reason')
  })

  it('без таблицы или при неизвестном сервисе — причина', () => {
    expect(ekTableTarget([], 'user-service', '')).toEqual({ reason: 'Table not selected' })
    expect(ekTableTarget([], 'user-service', 'user')).toEqual({ reason: 'Table not found' })
  })
})
