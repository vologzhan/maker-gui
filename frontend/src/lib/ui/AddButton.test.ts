import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import AddButton from './AddButton.svelte'
import { icons } from '../icons'

describe('AddButton', () => {
  it('зелёный плюс 20px, линия 2.5, видимый текст и подпись в title и aria-label', () => {
    const html = render(AddButton, { props: { text: 'Контроллер', label: 'Добавить контроллер' } }).body
    expect(html).toContain('>Контроллер<')
    expect(html).toContain('title="Добавить контроллер"')
    expect(html).toContain('aria-label="Добавить контроллер"')
    expect(html).toContain(icons.plus.d)
    expect(html).toContain('width: var(--icon-large)')
    expect(html).toContain('stroke-width="2.5"')
    expect(html).toMatch(/class="[^"]*\badd\b/)
  })
})
