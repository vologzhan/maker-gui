import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import RemoveButton from './RemoveButton.svelte'
import RemoveConfirm from './RemoveConfirm.svelte'
import { icons } from '../icons'

describe('RemoveButton', () => {
  it('красная корзина 20px с подписью в title и aria-label', () => {
    const html = render(RemoveButton, { props: { label: 'Удалить endpoint' } }).body
    expect(html).toContain('title="Удалить endpoint"')
    expect(html).toContain('aria-label="Удалить endpoint"')
    expect(html).toContain(icons.trash.d)
    expect(html).toContain('width: var(--icon-large)')
    expect(html).toMatch(/class="[^"]*\bdanger\b/)
  })
})

describe('RemoveConfirm', () => {
  it('до нажатия — только корзина, окна нет', () => {
    const html = render(RemoveConfirm, { props: { label: 'Удалить поле', dialog: { title: 'Удалить поле «x»?', text: 'Поле будет удалено.' }, onremove: () => {} } }).body
    expect(html).toContain('aria-label="Удалить поле"')
    expect(html).not.toContain('role="dialog"')
  })
})
