import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ containers: vi.fn(), composeUp: vi.fn(), composeDown: vi.fn() }))
vi.mock('../api/controller/service', () => ({ service: mocks }))

import { ComposeStore } from './compose.svelte'

beforeEach(() => {
  for (const m of Object.values(mocks)) m.mockReset()
  mocks.containers.mockResolvedValue({ has_compose: true, containers: [{ name: 'db', status: 'Up', ports: '' }] })
})

describe('ComposeStore: общее состояние Docker для страницы и меню', () => {
  it('up: пока команда идёт — busy, потом список контейнеров обновлён', async () => {
    let finish = () => {}
    mocks.composeUp.mockReturnValue(new Promise<void>((resolve) => (finish = resolve)))
    const store = new ComposeStore()

    const running = store.up('s1')
    expect(store.of('s1').busy).toBe(true)
    expect(store.of('s1').starting).toBe(true)
    finish()
    await running

    expect(mocks.composeUp).toHaveBeenCalledWith({ id: 's1' })
    expect(store.of('s1')).toEqual(expect.objectContaining({ busy: false, starting: false, failed: false, error: '' }))
    expect(store.of('s1').status?.containers).toHaveLength(1)
  })

  it('ошибка команды — текст ошибки, busy снят', async () => {
    mocks.composeDown.mockRejectedValue(new Error('boom'))
    const store = new ComposeStore()

    await store.down('s1')

    expect(store.of('s1').busy).toBe(false)
    expect(store.of('s1').error).toContain('boom')
  })

  it('состояние у каждого сервиса своё', async () => {
    const store = new ComposeStore()
    await store.refresh('s1')
    expect(store.of('s2').status).toBeNull()
  })
})
