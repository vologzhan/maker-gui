import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import AddServiceButton from './AddServiceButton.svelte'

describe('AddServiceButton: общий плюс «Добавить сервис» (TASK 1, 13; FAQ 2)', () => {
  it('без текста: плюс с подписью «Добавить сервис», видимого текста нет', () => {
    const html = render(AddServiceButton).body
    expect(html).toContain('aria-label="Добавить сервис"')
    expect(html).not.toContain('>Сервис<')
  })

  it('с текстом «Сервис» (панель над деревом): текст рядом с иконкой', () => {
    const html = render(AddServiceButton, { props: { text: 'Сервис' } }).body
    expect(html).toContain('>Сервис<')
    expect(html).toContain('aria-label="Добавить сервис"')
  })
})
