import { describe, expect, it } from 'vitest'
import { nextIndex, tabStops } from './focusTrap'

describe('nextIndex: Tab внутри окна', () => {
  it('Tab идёт по кругу вперёд', () => {
    expect(nextIndex(3, 0, false)).toBe(1)
    expect(nextIndex(3, 2, false)).toBe(0)
  })

  it('Shift+Tab идёт по кругу назад', () => {
    expect(nextIndex(3, 1, true)).toBe(0)
    expect(nextIndex(3, 0, true)).toBe(2)
  })

  it('фокус вне окна: Tab — первый, Shift+Tab — последний', () => {
    expect(nextIndex(3, -1, false)).toBe(0)
    expect(nextIndex(3, -1, true)).toBe(2)
  })

  it('нет элементов — переход не нужен', () => {
    expect(nextIndex(0, -1, false)).toBe(-1)
  })
})

describe('tabStops: остановки Tab', () => {
  const radio = (id: string, group: string, checked = false) => ({ id, group, checked })
  const button = (id: string) => ({ id, group: null, checked: false })

  it('из группы radio — одна: выбранная, иначе первая; остальное без изменений', () => {
    const items = [button('all'), radio('a1', 'a', true), radio('a2', 'a'), radio('b1', 'b'), radio('b2', 'b', true), radio('c1', 'c'), radio('c2', 'c'), button('cancel')]
    expect(tabStops(items).map((i) => i.id)).toEqual(['all', 'a1', 'b2', 'c1', 'cancel'])
  })
})
