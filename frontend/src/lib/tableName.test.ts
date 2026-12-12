import { describe, expect, it } from 'vitest'
import { followTableName, m2mTableName } from './tableName'

describe('имя таблицы-связки по умолчанию', () => {
  it('склеивает выбранные таблицы через _', () => {
    expect(m2mTableName(['post', 'tag'])).toBe('post_tag')
    expect(m2mTableName(['post', ''])).toBe('post')
    expect(m2mTableName(['', ''])).toBe('')
  })

  it('пустое или прежнее имя по умолчанию следует за таблицами, ручное — нет', () => {
    expect(followTableName('', ['', ''], ['post', 'tag'])).toBe('post_tag')
    expect(followTableName('post_tag', ['post', 'tag'], ['post', 'user'])).toBe('post_user')
    expect(followTableName('custom', ['post', 'tag'], ['post', 'user'])).toBe('custom')
  })
})
