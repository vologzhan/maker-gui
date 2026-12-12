import { describe, expect, it } from 'vitest'
import { hasRenameValue } from './names'

describe('hasRenameValue (№21): inline-переименование в дереве', () => {
  it('пустое имя — отмена, запрос не уходит', () => {
    expect(hasRenameValue('')).toBe(false)
  })

  it('введённое имя — переименование', () => {
    expect(hasRenameValue('users')).toBe(true)
  })
})
