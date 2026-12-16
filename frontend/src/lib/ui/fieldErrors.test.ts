import { describe, expect, it } from 'vitest'
import { HttpError } from '../../api/http'
import { errorsOf, fieldMessage, hasConfirm } from './fieldErrors'

const errors = [
  { name: 'name', message: 'required' },
  { name: 'items[0].description', message: 'minimum length 3' },
]

describe('fieldMessage', () => {
  it('находит сообщение по имени поля, включая items[0].name', () => {
    expect(fieldMessage(errors, 'name')).toBe('required')
    expect(fieldMessage(errors, 'items[0].description')).toBe('minimum length 3')
  })

  it('пусто, если у поля нет ошибки', () => {
    expect(fieldMessage(errors, 'path')).toBe('')
  })
})

describe('errorsOf', () => {
  it('отдаёт errors у HttpError и пустой список для остальных ошибок', () => {
    expect(errorsOf(new HttpError('required', 400, errors))).toEqual(errors)
    expect(errorsOf(new Error('disk'))).toEqual([])
  })
})

describe('hasConfirm: «Review changes» нужна только при ошибке с confirm своего поля (шаг 7)', () => {
  it('true, когда у поля ошибка с confirm', () => {
    expect(hasConfirm([{ name: 'request_id', message: 'Wait', confirm: true }], 'request_id')).toBe(true)
  })

  it('false: обычная ошибка поля, ошибка другого поля с confirm, пустой список', () => {
    expect(hasConfirm([{ name: 'name', message: 'required', confirm: false }], 'name')).toBe(false)
    expect(hasConfirm([{ name: 'response_id', message: 'Wait', confirm: true }], 'request_id')).toBe(false)
    expect(hasConfirm([], 'name')).toBe(false)
  })
})
