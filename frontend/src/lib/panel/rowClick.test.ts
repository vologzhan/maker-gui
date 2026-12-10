import { describe, expect, it } from 'vitest'
import { rowClickOpens } from './rowClick'

describe('rowClickOpens: когда клик по строке открывает страницу (FAQ 8, 9, 17)', () => {
  it('клик мышью по строке без выделения открывает', () => {
    expect(rowClickOpens({ inActions: false, keyboard: false, selectedText: '' })).toBe(true)
  })

  it('клик в ячейке кнопок (кнопки, диалог удаления) не открывает (CODE_REVIEW 4)', () => {
    expect(rowClickOpens({ inActions: true, keyboard: false, selectedText: '' })).toBe(false)
    expect(rowClickOpens({ inActions: true, keyboard: true, selectedText: '' })).toBe(false)
  })

  it('протяжка мышью с выделением текста не открывает (CODE_REVIEW 5)', () => {
    expect(rowClickOpens({ inActions: false, keyboard: false, selectedText: 'search' })).toBe(false)
  })

  it('Enter на ссылке имени открывает, даже если где-то выделен текст', () => {
    expect(rowClickOpens({ inActions: false, keyboard: true, selectedText: 'search' })).toBe(true)
  })
})
