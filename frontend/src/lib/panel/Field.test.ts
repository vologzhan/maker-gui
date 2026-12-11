import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Field from './Field.svelte'

const noop = () => Promise.resolve()

describe('Field: предупреждение warning', () => {
  it('жёлтая рамка (warned, не invalid) и текст под полем, без подсказки при наведении; без warning — нет', () => {
    const html = render(Field, { props: { label: 'Name', value: '', warning: 'Задайте своё имя', onsave: noop } }).body
    expect(html).toMatch(/<label class="field[^"]*\bwarned\b/)
    expect(html).not.toMatch(/\binvalid\b/)
    expect(html.replace(/<!--[\s\S]*?-->/g, '')).toMatch(/<input[^>]*>\s*<span class="warning[^"]*">Задайте своё имя<\/span>/)
    expect(html).not.toContain('title=')
    const plain = render(Field, { props: { label: 'Name', value: '', onsave: noop } }).body
    expect(plain).not.toMatch(/\bwarned\b/)
    expect(plain).not.toContain('title=')
  })
})

describe('Field: обязательное поле (№21)', () => {
  it('пустое обязательное поле — «не заполнено» под подписью', () => {
    const html = render(Field, { props: { label: 'Path', value: '', required: true, onsave: noop } }).body
    expect(html).toContain('not filled')
  })

  it('при hideLabel подсказка выводится рядом с полем', () => {
    const html = render(Field, { props: { label: 'Path', value: '', required: true, hideLabel: true, onsave: noop } }).body
    expect(html).toContain('not filled')
  })

  it('заполненное обязательное поле и необязательное пустое — подсказки нет', () => {
    const filled = render(Field, { props: { label: 'Path', value: '/x', required: true, onsave: noop } }).body
    expect(filled).not.toContain('not filled')
    const optional = render(Field, { props: { label: 'Path', value: '', onsave: noop } }).body
    expect(optional).not.toContain('not filled')
  })
})
