import { describe, expect, it } from 'vitest'
import { addLabel, addProps, removeLabel } from './dictionary'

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

describe('addProps: текст и подпись плюса', () => {
  it('текст — имя вида в именительном падеже, подпись — «Добавить <что>»', () => {
    expect(['service', 'controller', 'entity', 'm2m', 'endpoint', 'dto', 'field', 'column'].map((k) => addProps(k as never).text)).toEqual([
      'Сервис', 'Контроллер', 'Таблица', 'Таблица many-to-many', 'Endpoint', 'Тип DTO', 'Поле', 'Колонка',
    ])
    expect(addProps('m2m').label).toBe('Добавить таблицу many-to-many')
  })

  it('с именем: текст — имя, подпись — «Добавить <что> <имя>»', () => {
    expect(addProps('column', 'created_at')).toEqual({ text: 'created_at', label: 'Добавить колонку created_at' })
  })
})
