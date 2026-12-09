import { describe, expect, it } from 'vitest'
import { HttpError } from '../../api/http'
import type { ServiceContainers } from '../../api/response/service'
import { composeErrorText, composeVisible } from './compose'

describe('блок контейнеров: показ (TASK 7, FAQ 5)', () => {
  it('ответ без docker-compose.yaml — блок скрыт', () => {
    const resp: ServiceContainers = { has_compose: false, containers: [] }
    expect(composeVisible(resp, false)).toBe(false)
  })

  it('до ответа статуса нет — блок скрыт', () => {
    expect(composeVisible(null, false)).toBe(false)
  })

  it('есть docker-compose.yaml — блок виден, даже без запущенных контейнеров', () => {
    expect(composeVisible({ has_compose: true, containers: [] }, false)).toBe(true)
  })

  it('статус не получен из-за ошибки — блок виден, чтобы показать ошибку и повторить', () => {
    expect(composeVisible(null, true)).toBe(true)
  })
})

describe('блок контейнеров: вывод ошибки (FAQ 5, 12)', () => {
  it('HttpError — текст вывода команды из сообщения ошибки', () => {
    const error = new HttpError('invalid hostPort: 85433', 500)
    expect(composeErrorText(error)).toBe('invalid hostPort: 85433')
  })

  it('не Error — строковое представление', () => {
    expect(composeErrorText('boom')).toBe('boom')
  })
})
