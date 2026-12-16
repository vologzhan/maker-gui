import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import SourceChecks from './SourceChecks.svelte'
import { NO_SOURCES } from '../fieldType'

describe('SourceChecks: ошибка имени заголовка (замечание 5)', () => {
  it('ошибка header выводится под полем Header', () => {
    const body = render(SourceChecks, {
      props: { sources: { ...NO_SOURCES, from_header: true }, header: 'Плохое имя', hint: 'User-Id', headerMessage: 'Header name is not valid', onsave: async () => {} } as never,
    }).body
    expect(body).toContain('Header name is not valid')
  })
})

describe('SourceChecks: «Review changes» при confirm (шаг 7)', () => {
  const base = { sources: { ...NO_SOURCES, from_path: true }, header: '', hint: '', onsave: async () => {} }

  it('ошибка источника и переданное действие — кнопка под блоком', () => {
    const body = render(SourceChecks, { props: { ...base, message: 'Other services use it', review: true } as never }).body
    expect(body.indexOf('Other services use it')).toBeLessThan(body.indexOf('Review changes'))
  })

  it('ошибка заголовка тоже получает кнопку', () => {
    const body = render(SourceChecks, { props: { ...base, sources: { ...NO_SOURCES, from_header: true }, headerMessage: 'Used', review: true } as never }).body
    expect(body).toContain('Review changes')
  })

  it('без ошибки или без действия — кнопки нет', () => {
    expect(render(SourceChecks, { props: { ...base, review: false } as never }).body).not.toContain('Review changes')
    expect(render(SourceChecks, { props: { ...base, message: 'Other services use it' } as never }).body).not.toContain('Review changes')
  })
})

describe('ReviewButton: общая кнопка «Review changes» (шаг 7)', () => {
  it('SourceChecks выводит кнопку из lib/ui с текстом словаря', () => {
    const base = { sources: NO_SOURCES, header: '', hint: '', onsave: async () => null }
    const body = render(SourceChecks, { props: { ...base, message: 'x', review: true } as never }).body
    expect(body).toMatch(/<button[^>]*>Review changes<\/button>/)
  })
})
