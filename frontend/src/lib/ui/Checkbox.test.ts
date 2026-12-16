import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Checkbox from './Checkbox.svelte'

const noop = () => {}

describe('Checkbox', () => {
  it('без текста — только чекбокс с aria-label, состояние и disabled', () => {
    const html = render(Checkbox, { props: { label: 'Unique', checked: true, disabled: true, onchange: noop } }).body
    expect(html).not.toContain('<label')
    expect(html).toMatch(/<input type="checkbox" aria-label="Unique"[^>]*checked[^>]*disabled/)
  })

  it('с текстом — подпись рядом и подсказка на всей метке', () => {
    const html = render(Checkbox, { props: { text: 'many-to-many', title: 'Enable PK first', checked: false, onchange: noop } }).body
    expect(html.replace(/<!--[\s\S]*?-->/g, '')).toMatch(/<label class="checkbox[^"]*" title="Enable PK first"><input type="checkbox"[^>]*>\s*<span>many-to-many<\/span>/)
    expect(html).not.toMatch(/<input[^>]*checked/)
  })

})
