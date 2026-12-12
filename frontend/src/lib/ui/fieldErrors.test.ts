import { describe, expect, it } from 'vitest'
import { HttpError } from '../../api/http'
import { errorsOf, fieldMessage } from './fieldErrors'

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
