import { describe, expect, it } from 'vitest'
import { toKebab } from './strcase'

describe('toKebab — как KebabCase из go-strcase', () => {
  it.each([
    ['', ''],
    ['user', 'user'],
    ['user_profile', 'user-profile'],
    ['UserProfile', 'user-profile'],
    ['userProfile', 'user-profile'],
    ['HTTPServer', 'http-server'],
    ['  user  profile ', 'user-profile'],
    ['user__profile', 'user-profile'],
    ['user2fa', 'user2fa'],
    ['userID', 'user-id'],
    ['пользователь', 'пользователь'],
  ])('%j → %j', (input, expected) => {
    expect(toKebab(input)).toBe(expected)
  })
})
