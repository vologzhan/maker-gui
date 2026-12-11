import { describe, expect, it } from 'vitest'
import { methodColor } from './methodColor'

describe('methodColor', () => {
  it('GET синий, POST зелёный, PUT и PATCH оранжевые, DELETE красный', () => {
    expect(methodColor('GET')).toBe('var(--method-get)')
    expect(methodColor('POST')).toBe('var(--method-post)')
    expect(methodColor('PUT')).toBe('var(--method-change)')
    expect(methodColor('PATCH')).toBe('var(--method-change)')
    expect(methodColor('DELETE')).toBe('var(--method-delete)')
  })

  it('прочие методы серые', () => {
    expect(methodColor('HEAD')).toBe('var(--method-other)')
    expect(methodColor('OPTIONS')).toBe('var(--method-other)')
  })

  it('регистр не важен: метод из дерева (Post) красится как POST', () => {
    expect(methodColor('Post')).toBe('var(--method-post)')
    expect(methodColor('delete')).toBe('var(--method-delete)')
  })
})
