import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ToggleLink from './ToggleLink.svelte'

const onclick = () => {}

describe('ToggleLink: «Показать X» / «Скрыть X» без смены ширины', () => {
  it('обе подписи в разметке, видна одна: закрыт — «Показать», открыт — «Скрыть»', () => {
    const closed = render(ToggleLink, { props: { open: false, showText: 'Show SQL', hideText: 'Hide SQL', onclick } }).body
    expect(closed).toContain('aria-label="Show SQL"')
    expect(closed).toMatch(/<span class="[^"]*\boff\b[^"]*">Hide SQL<\/span>/)
    expect(closed).not.toMatch(/<span class="[^"]*\boff\b[^"]*">Show SQL<\/span>/)
    const opened = render(ToggleLink, { props: { open: true, showText: 'Show SQL', hideText: 'Hide SQL', onclick } }).body
    expect(opened).toContain('aria-label="Hide SQL"')
    expect(opened).toMatch(/<span class="[^"]*\boff\b[^"]*">Show SQL<\/span>/)
  })
})
