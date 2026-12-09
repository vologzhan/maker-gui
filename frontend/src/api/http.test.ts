import { afterEach, describe, expect, it, vi } from 'vitest'
import { call } from './http'

function mockFetch(status = 200, body: unknown = {}) {
  const fn = vi.fn(async (_url: string, _init?: RequestInit) => {
    const text = body === undefined ? '' : JSON.stringify(body)
    return new Response(text, {
      status,
      headers: { 'Content-Type': 'application/json' },
    })
  })
  vi.stubGlobal('fetch', fn)
  return fn
}

/** Первый вызов fetch: адрес и параметры запроса. */
function firstCall(fn: ReturnType<typeof mockFetch>): [string, RequestInit] {
  const [url, init] = fn.mock.calls[0]
  return [String(url), init ?? {}]
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('call', () => {
  it('Put подставляет :id из поля и шлёт остальные поля телом', async () => {
    const fetch = mockFetch()

    await call('Put', '/api/x/:id', { id: 'abc', name: 'new' })

    expect(firstCall(fetch)[0]).toBe('/api/x/abc')
    expect(firstCall(fetch)[1].method).toBe('PUT')
    expect(JSON.parse(String(firstCall(fetch)[1].body))).toEqual({ name: 'new' })
  })

  it('GET кладёт поля в query, а не в тело', async () => {
    const fetch = mockFetch()

    await call('Get', '/api/tree', { service: 'a b', deep: true })

    expect(firstCall(fetch)[0]).toBe('/api/tree?service=a+b&deep=true')
    expect(firstCall(fetch)[1].method).toBe('GET')
    expect(firstCall(fetch)[1].body).toBeUndefined()
  })

  it('возвращает распарсенный JSON ответа', async () => {
    mockFetch(200, { templates: ['go', 'maker'] })

    const res = await call<{ templates: string[] }>('Get', '/api/tree', {})

    expect(res).toEqual({ templates: ['go', 'maker'] })
  })

  it('не-2xx бросает исключение с message и статусом', async () => {
    mockFetch(409, { message: 'имя занято' })

    const err = await call('Post', '/api/service', { name: 'x' }).catch((e: unknown) => e)

    expect(err).toBeInstanceOf(Error)
    expect((err as Error).message).toBe('имя занято')
    expect((err as Error & { status: number }).status).toBe(409)
  })
})
