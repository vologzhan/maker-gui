import { describe, expect, it } from 'vitest'
import { moveBody } from './dtoSave'

describe('moveBody: перенос Dto (замечание 6)', () => {
  it('в запрос уходит имя из черновика, а не сохранённое', () => {
    expect(moveBody({ id: 'd1', name: 'busy_name' }, { id: 'f2' })).toEqual({ id: 'd1', name: 'busy_name', file_id: 'f2' })
  })
})
