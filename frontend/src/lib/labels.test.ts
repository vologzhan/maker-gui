import { describe, expect, it } from 'vitest'
import { addLabel, addText, removeLabel } from './labels'

describe('подписи + и корзины (FAQ 13)', () => {
  it('«Добавить <что>» для всех видов', () => {
    expect(addLabel('service')).toBe('Добавить сервис')
    expect(addLabel('controller')).toBe('Добавить контроллер')
    expect(addLabel('entity')).toBe('Добавить таблицу')
    expect(addLabel('endpoint')).toBe('Добавить endpoint')
    expect(addLabel('dto')).toBe('Добавить тип')
    expect(addLabel('field')).toBe('Добавить поле')
    expect(addLabel('column')).toBe('Добавить колонку')
  })

  it('«Удалить <что>» для всех видов', () => {
    expect(removeLabel('service')).toBe('Удалить сервис')
    expect(removeLabel('controller')).toBe('Удалить контроллер')
    expect(removeLabel('entity')).toBe('Удалить таблицу')
    expect(removeLabel('endpoint')).toBe('Удалить endpoint')
    expect(removeLabel('dto')).toBe('Удалить тип')
    expect(removeLabel('field')).toBe('Удалить поле')
    expect(removeLabel('column')).toBe('Удалить колонку')
  })
})

describe('текст плюса под списком', () => {
  it('имя вида в именительном падеже', () => {
    expect(['service', 'controller', 'entity', 'endpoint', 'dto', 'field', 'column'].map((k) => addText(k as never))).toEqual([
      'Сервис', 'Контроллер', 'Таблица', 'Endpoint', 'Тип DTO', 'Поле', 'Колонка',
    ])
  })
})
