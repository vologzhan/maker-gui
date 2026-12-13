import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import AddButton from './AddButton.svelte'
import { icons } from '../icons'

describe('AddButton', () => {
  it('зелёный плюс 16px, линия 2, видимый текст и подпись в title и aria-label', () => {
    const html = render(AddButton, { props: { text: 'Controller', label: 'Add controller' } }).body
    expect(html).toContain('>Controller<')
    expect(html).toContain('title="Add controller"')
    expect(html).toContain('aria-label="Add controller"')
    expect(html).toContain(icons.plus.d)
    expect(html).toContain('width: var(--icon-base)')
    expect(html).toContain('stroke-width="2"')
    expect(html).toMatch(/class="[^"]*\badd\b/)
  })
})
