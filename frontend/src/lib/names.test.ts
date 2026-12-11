import { describe, expect, it } from 'vitest'
import { hasNameEdit, hasRenameValue, nameInput, namePlaceholder } from './names'

describe('nameInput (FAQ 4): поле имени узла с default_name пустое', () => {
  it('у узла с default_name значение поля — пустая строка', () => {
    expect(nameInput(true, 'new_table')).toBe('')
  })

  it('у узла с обычным именем значение поля — имя', () => {
    expect(nameInput(false, 'users')).toBe('users')
  })
})

describe('hasNameEdit (FAQ 4): пустое поле у default_name — не правка', () => {
  it('default_name и пустое поле — правки нет', () => {
    expect(hasNameEdit(true, '')).toBe(false)
  })

  it('обычное имя и пустое поле — правка есть (бэкенд подберёт имя)', () => {
    expect(hasNameEdit(false, '')).toBe(true)
  })

  it('default_name и введённое имя — правка есть', () => {
    expect(hasNameEdit(true, 'users')).toBe(true)
  })
})

describe('namePlaceholder: имя по умолчанию — подсказкой в пустом поле', () => {
  it('у узла с default_name — само имя, у обычного — пусто', () => {
    expect(namePlaceholder(true, 'new_table')).toBe('new_table')
    expect(namePlaceholder(false, 'users')).toBe('')
  })
})

describe('hasRenameValue (№21): inline-переименование в дереве', () => {
  it('пустое имя — отмена, запрос не уходит', () => {
    expect(hasRenameValue('')).toBe(false)
  })

  it('введённое имя — переименование', () => {
    expect(hasRenameValue('users')).toBe(true)
  })
})
