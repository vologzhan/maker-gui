import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import M2mDialog from './M2mDialog.svelte'
import type { TreeNode } from './tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, name, path: [], menu: 'item', draft, missing: [], parent: null, children, data: null } as TreeNode
}

describe('M2mDialog (FAQ 57)', () => {
  it('два выбора из записанных таблиц раздела, «Создать» недоступна, пока не выбраны обе', () => {
    const anchor = node('entities', 'Таблицы', [node('entity', 'post'), node('entity', 'tag'), node('entity', 'draft_one', [], true)])
    const html = render(M2mDialog, { props: { anchor, onclose: () => {} } }).body
    expect(html.match(/<select/g)).toHaveLength(2)
    expect(html.match(/<option value="post"/g)).toHaveLength(2)
    expect(html.match(/<option value="tag"/g)).toHaveLength(2)
    expect(html).not.toContain('draft_one')
    expect(html).toMatch(/<button class="primary[^"]*" disabled[^>]*>Создать</)
  })
})
