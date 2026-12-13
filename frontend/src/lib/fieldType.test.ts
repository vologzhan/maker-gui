import { describe, expect, it } from 'vitest'
import { defaultSources, hasSources, NO_SOURCES } from './fieldType'

describe('hasSources (№32)', () => {
  it('источники есть только у поля Request', () => {
    expect(hasSources('request')).toBe(true)
    expect(hasSources('response')).toBe(false)
    expect(hasSources(null)).toBe(false)
  })
})

describe('defaultSources (№34)', () => {
  it('Dto, который используют только GET или DELETE, — поле в query', () => {
    expect(defaultSources('request', true)).toEqual({ ...NO_SOURCES, from_query: true })
  })

  it('иначе — поле в body', () => {
    expect(defaultSources('request', false)).toEqual({ ...NO_SOURCES, from_body: true })
  })

  it('у Response источников нет', () => {
    expect(defaultSources('response', true)).toEqual(NO_SOURCES)
  })
})
