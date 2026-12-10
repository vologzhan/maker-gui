import { describe, expect, it } from 'vitest'
import { isRemoveTarget } from './removeHover'

/** Элемент, у которого closest находит предка только по selector из found. */
const el = (found: string | null) => ({ closest: (s: string) => (s === found ? {} : null) }) as unknown as EventTarget

describe('isRemoveTarget: курсор на корзине', () => {
  it('иконка внутри корзины — корзина', () => {
    expect(isRemoveTarget(el('.icon-button.danger'))).toBe(true)
  })

  it('прочие элементы и не элементы — нет', () => {
    expect(isRemoveTarget(el(null))).toBe(false)
    expect(isRemoveTarget(null)).toBe(false)
    expect(isRemoveTarget({} as EventTarget)).toBe(false)
  })
})
