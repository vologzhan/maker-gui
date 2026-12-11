import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import TextInput from './TextInput.svelte'

describe('TextInput', () => {
  it('текстовое поле со значением, подписью и подсказкой', () => {
    const html = render(TextInput, { props: { value: 'item', label: 'Name', placeholder: 'Items' } }).body
    expect(html).toMatch(/<input type="text" aria-label="Name"[^>]*value="item"[^>]*placeholder="Items"/)
  })

  it('рамка: invalid — красная ошибка, warning — жёлтая только явно', () => {
    expect(render(TextInput, { props: { warning: true } }).body).toMatch(/class="[^"]*\bwarning\b/)
    expect(render(TextInput, { props: { invalid: true } }).body).toMatch(/class="[^"]*\binvalid\b/)
  })
})
