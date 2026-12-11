import { describe, expect, it } from 'vitest'
import { CONTROLLER_PATH } from './follow'
import { follower } from './follow.svelte'

describe('follower — путь на странице следует за вводом имени', () => {
  it('ввод пересчитывает путь сразу, новые данные узла сбрасывают ввод', () => {
    const node = $state({ name: 'user', path: '/api/user' })
    const path = follower(CONTROLLER_PATH, () => node.name, () => node.path)
    expect(path.target).toBe('/api/user')
    path.input('user_pro')
    expect(path.target).toBe('/api/user-pro')
    node.name = 'other'
    node.path = '/api/other'
    expect(path.target).toBe('/api/other')
  })

  it('без ввода путь как есть: пустой путь контроллера не подменяется выведенным', () => {
    const node = $state({ name: 'user', path: '' })
    const path = follower(CONTROLLER_PATH, () => node.name, () => node.path)
    expect(path.target).toBe('')
  })

  it('путь, заданный вручную, не меняется при вводе имени', () => {
    const node = $state({ name: 'user', path: '/v1/users' })
    const path = follower(CONTROLLER_PATH, () => node.name, () => node.path)
    path.input('users')
    expect(path.target).toBe('/v1/users')
  })
})
