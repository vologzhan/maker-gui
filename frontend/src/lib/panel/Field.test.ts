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

describe('Field: предупреждение warning', () => {
  it('жёлтая рамка (warned, не invalid) и текст под полем, без подсказки при наведении; без warning — нет', () => {
    const html = render(Field, { props: { label: 'Имя', value: '', warning: 'Задайте своё имя', onsave: noop } }).body
    expect(html).toMatch(/<label class="field[^"]*\bwarned\b/)
    expect(html).not.toMatch(/\binvalid\b/)
    expect(html.replace(/<!--[\s\S]*?-->/g, '')).toMatch(/<input[^>]*>\s*<span class="warning[^"]*">Задайте своё имя<\/span>/)
    expect(html).not.toContain('title=')
    const plain = render(Field, { props: { label: 'Имя', value: '', onsave: noop } }).body
    expect(plain).not.toMatch(/\bwarned\b/)
    expect(plain).not.toContain('title=')
  })
})
