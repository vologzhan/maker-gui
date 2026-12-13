import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import EditTable from './EditTable.svelte'

const children = createRawSnippet(() => ({ render: () => '<tr><td>x</td></tr>' }))

describe('EditTable: общая таблица колонок, полей и связей', () => {
  it('шапка по heads, строки — в tbody', () => {
    const html = render(EditTable, { props: { heads: ['Name', 'Type', ''], widths: [], minWidth: '0', empty: false, emptyText: 'Empty.', children } }).body
    expect([...html.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1])).toEqual(['Name', 'Type', ''])
    expect(html).toMatch(/<tbody[^>]*>(?:<!--[^>]*-->)*<tr><td>x<\/td><\/tr>/)
    expect(html).not.toContain('Empty.')
  })

  it('пустая — подсказка emptyText', () => {
    const html = render(EditTable, { props: { heads: ['Name'], widths: [], minWidth: '0', empty: true, emptyText: 'No columns', children } }).body
    expect(html).toContain('No columns')
  })
})
