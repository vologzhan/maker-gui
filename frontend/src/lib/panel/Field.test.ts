import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Field from './Field.svelte'

const noop = () => Promise.resolve()

describe('Field: select без текущего значения в вариантах', () => {
  it('пустое значение — скрытый пустой вариант: select пуст, выбрать пустое нельзя', () => {
    const html = render(Field, { props: { label: 'FK-таблица', kind: 'select', options: ['user', 'post'], value: '', onsave: noop } }).body
    expect(html).toMatch(/<option value="" disabled(="")? hidden(="")?[^>]*>/)
    expect(html.match(/<option/g)).toHaveLength(3)
  })

  it('значение есть в вариантах — скрытого варианта нет', () => {
    const html = render(Field, { props: { label: 'FK-таблица', kind: 'select', options: ['user', 'post'], value: 'user', onsave: noop } }).body
    expect(html).not.toContain('hidden')
    expect(html.match(/<option/g)).toHaveLength(2)
  })
})
