import { describe, expect, it } from 'vitest'
import { HttpError } from '../api/http'
import { errorText } from './toasts.svelte'

describe('errorText', () => {
  it('HttpError — текст из сообщения ошибки', () => {
    expect(errorText(new HttpError('invalid hostPort: 85433', 500))).toBe('invalid hostPort: 85433')
  })

  it('не Error — строковое представление', () => {
    expect(errorText('boom')).toBe('boom')
  })
})
