import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import AddButton from './AddButton.svelte'
import { icons } from './icons'

describe('AddButton (FAQ 2, 4, 13, 15)', () => {
  it('видимый текст — имя вида («+ Контроллер»), подпись «Добавить <что>» в title и aria-label', () => {
    const html = render(AddButton, { props: { kind: 'controller' } }).body
    expect(html).toContain('title="Добавить контроллер"')
    expect(html).toContain('aria-label="Добавить контроллер"')
    expect(html).toContain('>Контроллер<')
  })

  it('зелёная иконка плюс 20px, толщина линии 2.5', () => {
    const html = render(AddButton, { props: { kind: 'endpoint' } }).body
    expect(html).toContain(icons.plus.d)
    expect(html).toContain('width: var(--icon-large)')
    expect(html).toContain('stroke-width="2.5"')
    expect(html).toMatch(/class="[^"]*\badd\b/)
  })

  it('необязательный видимый текст выводится рядом с иконкой (кнопка «Сервис» над деревом)', () => {
    const html = render(AddButton, { props: { kind: 'service', text: 'Сервис' } }).body
    expect(html).toContain('>Сервис<')
    expect(html).toContain('aria-label="Добавить сервис"')
  })
})
