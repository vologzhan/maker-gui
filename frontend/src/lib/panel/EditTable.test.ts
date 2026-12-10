import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import EditTable from './EditTable.svelte'

const children = createRawSnippet(() => ({ render: () => '<tr><td>x</td></tr>' }))

describe('EditTable: общая таблица колонок, полей и связей', () => {
  it('шапка по heads, строки — в tbody', () => {
    const html = render(EditTable, { props: { heads: ['Имя', 'Тип', ''], empty: false, emptyText: 'Пусто.', children } }).body
    expect([...html.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1])).toEqual(['Имя', 'Тип', ''])
    expect(html).toMatch(/<tbody[^>]*>(?:<!--[^>]*-->)*<tr><td>x<\/td><\/tr>/)
    expect(html).not.toContain('Пусто.')
  })

  it('пустая — подсказка emptyText', () => {
    const html = render(EditTable, { props: { heads: ['Имя'], empty: true, emptyText: 'Колонок пока нет.', children } }).body
    expect(html).toContain('Колонок пока нет.')
  })
})
