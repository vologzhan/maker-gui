import { describe, expect, it } from 'vitest'
import { CONTROLLER_PATH, ENDPOINT_PATH, followed } from './follow'

describe('followed — followPath бэкенда (FAQ 15)', () => {
  it('выведенный из прежнего имени путь пересчитывается', () => {
    expect(followed(CONTROLLER_PATH, 'user', '/api/user', 'UserProfile')).toBe('/api/user-profile')
    expect(followed(ENDPOINT_PATH, 'get', '/get', 'get_all')).toBe('/get-all')
  })

  it('заданный вручную путь сохраняется', () => {
    expect(followed(CONTROLLER_PATH, 'user', '/v1/users', 'users')).toBe('/v1/users')
    expect(followed(ENDPOINT_PATH, 'get', '/:id', 'get_one')).toBe('/:id')
  })

  it('пустой путь: у контроллера следует (бэкенд подставит выведенный), у endpoint — свой (FAQ 26)', () => {
    expect(followed(CONTROLLER_PATH, '', '', 'user')).toBe('/api/user')
    expect(followed(ENDPOINT_PATH, 'get', '', 'get_all')).toBe('')
  })
})
