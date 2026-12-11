import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import GoToTableButton from './GoToTableButton.svelte'
import type { TreeNode } from '../tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = []): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, name, path: [], menu: 'item', draft: false, missing: [], parent: null, children, data: null } as TreeNode
}

describe('GoToTableButton (TASK 1, №3, №15, №22)', () => {
  const section = node('entities', 'Таблицы', [node('entity', 'post')])

  it('активна с подсказкой «Перейти к таблице»', () => {
    const html = render(GoToTableButton, { props: { section, table: 'post' } }).body
    expect(html).toContain('aria-label="Перейти к таблице"')
    expect(html).not.toMatch(/<button[^>]*disabled/)
  })

  it('без таблицы — видна, неактивна, подсказка — причина', () => {
    const html = render(GoToTableButton, { props: { section, table: '' } }).body
    expect(html).toMatch(/<button[^>]*disabled[^>]*title="Таблица не выбрана"/)
  })
})
