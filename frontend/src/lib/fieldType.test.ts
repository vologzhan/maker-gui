import { describe, expect, it } from 'vitest'
import { defaultSource, fieldLocks, sourceOptions, typeOptions } from './fieldType'

// скаляры приходят с бэкенда (TreeGet.field_types), FAQ 8
const SCALARS = ['int', 'datetime', 'uuid', 'string', 'float', 'json', 'bool']

describe('typeOptions', () => {
  it('пусто, скаляры и DTO-типы переданного контроллера', () => {
    expect(typeOptions(SCALARS, ['AlphaDto'])).toEqual([...SCALARS, 'AlphaDto'])
  })
})

describe('fieldLocks', () => {
  it('у path-поля имя и источник заблокированы', () => {
    expect(fieldLocks('request', 'path')).toMatchObject({ name: true, source: true, hasSource: true })
  })

  it('у response-поля источника нет', () => {
    expect(fieldLocks('response', '')).toMatchObject({ hasSource: false, name: false })
  })

  it('у поля запроса query и body имя и источник редактируются', () => {
    expect(fieldLocks('request', 'query')).toMatchObject({ name: false, source: false, hasSource: true })
  })
})

describe('sourceOptions', () => {
  it('у обычного поля нет path: path-поля создаются только из пути endpoint (FAQ 36)', () => {
    expect(sourceOptions(false)).toEqual(['query', 'body'])
  })

  it('у path-поля единственный вариант — path', () => {
    expect(sourceOptions(true)).toEqual(['path'])
  })
})

describe('defaultSource', () => {
  it('GET кладёт поле в query, остальные методы — в body (TASK 3)', () => {
    expect(defaultSource('GET')).toBe('query')
    expect(defaultSource('POST')).toBe('body')
    expect(defaultSource('DELETE')).toBe('body')
  })
})
