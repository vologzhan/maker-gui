import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import RemoveButton from './RemoveButton.svelte'
import { icons } from './icons'

describe('RemoveButton (FAQ 3, 5, 13)', () => {
  it('подпись «Удалить <что>» в title и aria-label', () => {
    const html = render(RemoveButton, { props: { kind: 'endpoint' } }).body
    expect(html).toContain('title="Удалить endpoint"')
    expect(html).toContain('aria-label="Удалить endpoint"')
    expect(html).toContain(icons.trash.d)
  })

  it('красная корзина 20px, линия 1.5', () => {
    const html = render(RemoveButton, { props: { kind: 'column' } }).body
    expect(html).toContain('width: var(--icon-large)')
    expect(html).toContain('stroke-width="1.5"')
    expect(html).toMatch(/class="[^"]*\bdanger\b/)
  })
})
