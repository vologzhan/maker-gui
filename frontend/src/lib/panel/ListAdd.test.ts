import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import ListAdd from './ListAdd.svelte'

const children = createRawSnippet(() => ({ render: () => '<span>plus</span>' }))

describe('ListAdd: ряд плюсов под списком', () => {
  it('обычный ряд — div, вложенный (строка сетки) — li с отступом', () => {
    expect(render(ListAdd, { props: { children } }).body).toMatch(/<div class="list-add[^"]*"><span>plus<\/span>/)
    expect(render(ListAdd, { props: { nested: true, children } }).body).toMatch(/<li class="list-add nested[^"]*"><span>plus<\/span>/)
  })
})
