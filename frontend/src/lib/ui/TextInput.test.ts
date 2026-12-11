import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import TextInput from './TextInput.svelte'

describe('TextInput', () => {
  it('текстовое поле со значением, подписью и подсказкой', () => {
    const html = render(TextInput, { props: { value: 'item', label: 'Name', placeholder: 'Items' } }).body
    expect(html).toMatch(/<input type="text" aria-label="Name"[^>]*value="item"[^>]*placeholder="Items"/)
  })

  it('состояния missing и invalid — классы рамки', () => {
    expect(render(TextInput, { props: { missing: true } }).body).toMatch(/class="[^"]*\bmissing\b/)
    expect(render(TextInput, { props: { invalid: true } }).body).toMatch(/class="[^"]*\binvalid\b/)
  })
})
