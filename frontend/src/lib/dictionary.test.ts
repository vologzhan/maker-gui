import { describe, expect, it } from 'vitest'
import { actionTitle, addLabel, addProps, noneLabel, plural, removeLabel } from './dictionary'

describe('подписи + и корзины (FAQ 13)', () => {
  it('«Добавить <что>» для всех видов', () => {
    expect(addLabel('service')).toBe('Add service')
    expect(addLabel('controller')).toBe('Add controller')
    expect(addLabel('entity')).toBe('Add table')
    expect(addLabel('endpoint')).toBe('Add endpoint')
    expect(addLabel('dto')).toBe('Add dto type')
    expect(addLabel('field')).toBe('Add field')
    expect(addLabel('column')).toBe('Add column')
  })

  it('«Удалить <что>» для всех видов', () => {
    expect(removeLabel('service')).toBe('Delete service')
    expect(removeLabel('controller')).toBe('Delete controller')
    expect(removeLabel('entity')).toBe('Delete table')
    expect(removeLabel('endpoint')).toBe('Delete endpoint')
    expect(removeLabel('dto')).toBe('Delete dto type')
    expect(removeLabel('field')).toBe('Delete field')
    expect(removeLabel('column')).toBe('Delete column')
  })
})

describe('addProps: текст и подпись плюса', () => {
  it('текст — имя вида в именительном падеже, подпись — «Добавить <что>»', () => {
    expect(['service', 'controller', 'entity', 'endpoint', 'dto', 'field', 'column'].map((k) => addProps(k as never).text)).toEqual([
      'Service', 'Controller', 'Table', 'Endpoint', 'Dto type', 'Field', 'Column',
    ])
  })

  it('с именем: текст — имя, подпись — «Добавить <что> <имя>»', () => {
    expect(addProps('column', 'created_at')).toEqual({ text: 'created_at', label: 'Add column created_at' })
  })
})

describe('noneLabel: пустой список — «No» и множественное число со строчной буквы, без точки', () => {
  it('выводится из many', () => {
    expect(noneLabel('column')).toBe('No columns')
    expect(noneLabel('dto')).toBe('No dto types')
  })
})

describe('plural: число и вид в одном тексте', () => {
  it('единственное и множественное число по ENTITY, строчными', () => {
    expect(plural('controller', 2)).toBe('2 controllers')
    expect(plural('endpoint', 1)).toBe('1 endpoint')
    expect(plural('dto', 1)).toBe('1 dto type')
    expect(plural('column', 0)).toBe('0 columns')
  })
})

describe('actionTitle: полное название действия для строки', () => {
  it('удаление называет объект строки, остальные действия — как есть', () => {
    expect(actionTitle('delete', 'column')).toBe('Delete column')
    expect(actionTitle('delete', 'table')).toBe('Delete table')
    expect(actionTitle('delete')).toBe('Delete')
    expect(actionTitle('unlink', 'table')).toBe('Unlink')
    expect(actionTitle('rename', 'column')).toBe('Rename')
    expect(actionTitle('keep', 'field')).toBe('Keep')
  })
})
