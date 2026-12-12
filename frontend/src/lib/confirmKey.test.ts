import { describe, expect, it } from 'vitest'
import { confirmKey } from './confirmKey'

describe('confirmKey: клавиши окна подтверждения удаления', () => {
  it('Enter удаляет, когда подтверждение доступно', () => {
    expect(confirmKey('Enter', true, false)).toBe('confirm')
  })

  it('Enter ничего не делает, пока имя не введено', () => {
    expect(confirmKey('Enter', false, false)).toBeNull()
  })

  it('Enter на кнопке окна остаётся кнопке', () => {
    expect(confirmKey('Enter', true, true)).toBeNull()
  })

  it('Enter во время набора (IME) пропускается', () => {
    expect(confirmKey('Enter', true, false, true)).toBeNull()
  })

  it('Escape отменяет, прочие клавиши — не окна', () => {
    expect(confirmKey('Escape', false, false)).toBe('cancel')
    expect(confirmKey('a', true, false)).toBeNull()
  })
})

describe('confirmKey: занятое окно и повтор Enter', () => {
  it('Enter с зажатой клавишей не подтверждает', () => {
    expect(confirmKey('Enter', true, false, false, false, true)).toBeNull()
  })

  it('пока окно занято, Enter и Escape не действуют', () => {
    expect(confirmKey('Enter', true, false, false, true)).toBeNull()
    expect(confirmKey('Escape', true, false, false, true)).toBeNull()
  })
})
