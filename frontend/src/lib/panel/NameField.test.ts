import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import NameField from './NameField.svelte'

const onsave = () => Promise.resolve()

describe('NameField: поле «Имя»', () => {
  it('показывает имя узла, подсказки нет', () => {
    const html = render(NameField, { props: { name: 'item', onsave } }).body
    expect(html).toContain('value="item"')
    expect(html).not.toContain('placeholder=')
  })
})
