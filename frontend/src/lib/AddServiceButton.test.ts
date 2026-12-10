import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import AddServiceButton from './AddServiceButton.svelte'

describe('AddServiceButton: общий плюс «+ Сервис» (TASK 1, 13; FAQ 2)', () => {
  it('текст «Сервис» рядом с иконкой, подпись «Добавить сервис»', () => {
    const html = render(AddServiceButton).body
    expect(html).toContain('>Сервис<')
    expect(html).toContain('aria-label="Добавить сервис"')
  })
})
