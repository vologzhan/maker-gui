import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import NameField from './NameField.svelte'

const onsave = () => Promise.resolve()

describe('NameField: поле «Имя» с именем по умолчанию (FAQ 4)', () => {
  it('у default_name поле пустое, имя — подсказкой', () => {
    const html = render(NameField, { props: { name: 'item', defaultName: true, onsave } }).body
    expect(html).toContain('placeholder="item"')
    expect(html).toMatch(/aria-label="Name"[^>]*value=""|value=""[^>]*aria-label="Name"/)
  })

  it('у заданного имени — значение, подсказки нет', () => {
    const html = render(NameField, { props: { name: 'item', defaultName: false, onsave } }).body
    expect(html).toContain('value="item"')
    expect(html).not.toContain('placeholder=')
  })
})
