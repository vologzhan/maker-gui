import { describe, expect, it } from 'vitest'
import { defaultFits, typeDefault } from './columnDefault'

describe('typeDefault: значение по умолчанию для типа', () => {
  it('по типу; у Nullable — NULL', () => {
    const types = ['int', 'float', 'bool', 'string', 'text', 'uuid', 'json', 'datetime', 'date', 'time']
    expect(types.map((t) => typeDefault(t, false))).toEqual(['0', '0', 'false', "''", "''", 'gen_random_uuid()', "'{}'", 'now()', 'now()', 'now()'])
    expect(typeDefault('int', true)).toBe('NULL')
    expect(typeDefault('fk', true)).toBe('NULL')
  })

  it('у FK без Nullable значения нет', () => {
    expect(typeDefault('fk', false)).toBe('')
  })
})

describe('defaultFits: значение подходит типу', () => {
  it('пустое подходит всем, NULL — только Nullable', () => {
    expect(defaultFits('', 'bool', false)).toBe(true)
    expect(defaultFits('NULL', 'int', true)).toBe(true)
    expect(defaultFits('NULL', 'int', false)).toBe(false)
  })

  it('числа: 0 подходит int и float, 1.5 — только float', () => {
    expect(defaultFits('0', 'float', false)).toBe(true)
    expect(defaultFits('1.5', 'int', false)).toBe(false)
    expect(defaultFits('0', 'bool', false)).toBe(false)
  })

  it("строки: '' подходит string и text, json — только корректный JSON", () => {
    expect(defaultFits("''", 'text', false)).toBe(true)
    expect(defaultFits("''", 'json', false)).toBe(false)
    expect(defaultFits("'{}'", 'json', false)).toBe(true)
    expect(defaultFits("'{}'", 'string', false)).toBe(true)
    expect(defaultFits("''", 'int', false)).toBe(false)
  })

  it('now() подходит datetime, date и time; uuid — gen_random_uuid() и литерал', () => {
    expect(['datetime', 'date', 'time'].every((t) => defaultFits('now()', t, false))).toBe(true)
    expect(defaultFits('now()', 'string', false)).toBe(false)
    expect(defaultFits('gen_random_uuid()', 'uuid', false)).toBe(true)
    expect(defaultFits("'6f1d2c3a-0b4e-4f5a-9c8d-7e6f5a4b3c2d'", 'uuid', false)).toBe(true)
  })

  it('FK — по типу PK цели', () => {
    expect(defaultFits('0', 'fk', false, 'int')).toBe(true)
    expect(defaultFits('0', 'fk', false, 'uuid')).toBe(false)
  })
})

describe('defaultFits: EK — по типу цели', () => {
  it('ek сверяется с типом PK цели, как fk', () => {
    expect(defaultFits('0', 'ek', false, 'int')).toBe(true)
    expect(defaultFits('0', 'ek', false, 'uuid')).toBe(false)
  })
})
