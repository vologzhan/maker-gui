import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import IconButton from './IconButton.svelte'
import { icons } from './icons'

describe('IconButton (FAQ 6, 8, 13)', () => {
  it('подпись идёт и в title, и в aria-label, путь берётся из icons', () => {
    const html = render(IconButton, { props: { icon: icons.trash, label: 'Удалить endpoint', danger: true } }).body
    expect(html).toContain('title="Удалить endpoint"')
    expect(html).toContain('aria-label="Удалить endpoint"')
    expect(html).toContain(icons.trash.d)
  })

  it('опасное действие — красный вариант', () => {
    const html = render(IconButton, { props: { icon: icons.trash, label: 'Удалить', danger: true } }).body
    expect(html).toMatch(/class="[^"]*\bdanger\b/)
  })

  it('без варианта опасности — признака нет', () => {
    const html = render(IconButton, { props: { icon: icons.plus, label: 'Endpoint' } }).body
    expect(html).not.toMatch(/class="[^"]*\bdanger\b/)
  })
})
