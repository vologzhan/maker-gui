import { describe, expect, it } from 'vitest'
import { menuPosition } from './menuPosition'

describe('menuPosition', () => {
  const win = { width: 1000, height: 600 }

  it('ставит меню в точку клика, если оно помещается', () => {
    expect(menuPosition({ x: 100, y: 100 }, { width: 180, height: 200 }, win)).toEqual({ x: 100, y: 100 })
  })

  it('поднимает меню к нижнему краю окна, если не помещается ниже клика', () => {
    expect(menuPosition({ x: 100, y: 500 }, { width: 180, height: 200 }, win)).toEqual({ x: 100, y: 400 })
  })

  it('сдвигает меню влево, если не помещается справа', () => {
    expect(menuPosition({ x: 950, y: 100 }, { width: 180, height: 200 }, win)).toEqual({ x: 820, y: 100 })
  })

  it('не уводит меню за верхний и левый край', () => {
    expect(menuPosition({ x: -5, y: 0 }, { width: 180, height: 900 }, win)).toEqual({ x: 0, y: 0 })
  })
})
