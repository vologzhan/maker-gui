import { describe, expect, it } from 'vitest'
import { tableTarget } from './goTo'
import type { TreeNode } from '../tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = []): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, name, path: [], menu: 'item', draft: false, missing: [], parent: null, children, data: null } as TreeNode
}

describe('tableTarget: кнопка «Перейти к таблице» (TASK 1, №15)', () => {
  const section = node('entities', 'Таблицы', [node('entity', 'post'), node('entity', 'tag')])

  it('пустое имя — неактивна, причина «Таблица не выбрана»', () => {
    expect(tableTarget(section, '')).toEqual({ reason: 'Таблица не выбрана' })
  })

  it('нет такой таблицы в разделе — неактивна, причина «Таблица не найдена»', () => {
    expect(tableTarget(section, 'ghost')).toEqual({ reason: 'Таблица не найдена' })
    expect(tableTarget(null, 'post')).toEqual({ reason: 'Таблица не найдена' })
  })

  it('имя существующей таблицы раздела — переход с подписью «Перейти к таблице»', () => {
    expect(tableTarget(section, 'post')).toMatchObject({ label: 'Перейти к таблице', go: expect.any(Function) })
  })
})
