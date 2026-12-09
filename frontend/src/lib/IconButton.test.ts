import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import IconButton from './IconButton.svelte'
import { icons } from './icons'

describe('IconButton (FAQ 6, 13)', () => {
  it('подпись идёт и в title, и в aria-label, путь берётся из icons', () => {
    const html = render(IconButton, { props: { icon: icons.trash, label: 'Удалить endpoint', variant: 'danger' } }).body
    expect(html).toContain('title="Удалить endpoint"')
    expect(html).toContain('aria-label="Удалить endpoint"')
    expect(html).toContain(icons.trash.d)
  })

  it('вид add — зелёный класс, без красного', () => {
    const html = render(IconButton, { props: { icon: icons.plus, label: 'Добавить поле', variant: 'add' } }).body
    expect(html).toMatch(/class="[^"]*\badd\b/)
    expect(html).not.toMatch(/class="[^"]*\bdanger\b/)
  })
})
