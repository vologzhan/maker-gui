import { describe, expect, it } from 'vitest'
import type { ServiceContainers } from '../../api/response/service'
import type { ComposeState } from '../compose.svelte'
import { composeVisible, dockerStatus } from './compose'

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

describe('dockerStatus: индикатор docker сервиса', () => {
  const state = (over: Partial<ComposeState>): ComposeState => ({ status: null, failed: false, busy: false, starting: false, error: '', ...over })
  const containers = (...statuses: string[]) => ({ has_compose: true, containers: statuses.map((status, i) => ({ name: `c${i}`, status, ports: '' })) })

  it('статус ещё не получен — индикатора нет', () => {
    expect(dockerStatus(state({}))).toBeNull()
  })

  it('нет docker-compose.yaml — индикатора нет', () => {
    expect(dockerStatus(state({ status: { has_compose: false, containers: [] } }))).toBeNull()
  })

  it('контейнер запущен — зелёный', () => {
    expect(dockerStatus(state({ status: containers('Up 5 seconds') }))?.tone).toBe('ok')
  })

  it('контейнеров нет или остановлены с кодом 0 — серый', () => {
    expect(dockerStatus(state({ status: containers() }))?.tone).toBe('off')
    expect(dockerStatus(state({ status: containers('Exited (0) 1 minute ago') }))?.tone).toBe('off')
  })

  it('ошибка команды, ошибка статуса или упавший контейнер — красный', () => {
    expect(dockerStatus(state({ status: containers('Up 1 second'), error: 'port is already allocated' }))?.tone).toBe('error')
    expect(dockerStatus(state({ failed: true, error: 'boom' }))?.tone).toBe('error')
    expect(dockerStatus(state({ status: containers('Exited (1) 2 seconds ago') }))?.tone).toBe('error')
  })

  it('docker запускается (идёт up или healthcheck ещё не прошёл) — жёлтый', () => {
    expect(dockerStatus(state({ starting: true, status: containers() }))?.tone).toBe('starting')
    expect(dockerStatus(state({ starting: true, error: 'old' }))?.tone).toBe('starting')
    expect(dockerStatus(state({ status: containers('Up 1 second (health: starting)') }))?.tone).toBe('starting')
    expect(dockerStatus(state({ status: containers('Up 9 seconds (healthy)') }))?.tone).toBe('ok')
  })
})
