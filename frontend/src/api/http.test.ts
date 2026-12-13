import { afterEach, describe, expect, it, vi } from 'vitest'
import { call, HttpError, type Sources } from './http'

function mockFetch(status = 200, body: unknown = {}) {
  const fn = vi.fn(async (_url: string, _init?: RequestInit) => {
    return new Response(status === 204 ? null : JSON.stringify(body), {
      status,
      headers: { 'Content-Type': 'application/json' },
    })
  })
  vi.stubGlobal('fetch', fn)
  return fn
}

function firstCall(fn: ReturnType<typeof mockFetch>): [string, RequestInit] {
  const [url, init] = fn.mock.calls[0]
  return [String(url), init ?? {}]
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('call', () => {
  it('каждое поле попадает ровно в один источник', async () => {
    const fetch = mockFetch()
    type Req = { id: string; trace: string; page: number; name: string; note: string }
    const sources: Sources<Req> = { id: 'path', trace: 'header:X-Trace', page: 'query', name: 'body', note: 'none' }

    await call('Put', '/api/x/:id', { id: 'a b', trace: 't1', page: 2, name: 'new', note: 'n' }, sources)

    const [url, init] = firstCall(fetch)
    expect(url).toBe('/api/x/a%20b?page=2')
    expect(init.method).toBe('PUT')
    expect(Object.fromEntries(new Headers(init.headers))).toEqual({ 'content-type': 'application/json', 'x-trace': 't1' })
    expect(JSON.parse(String(init.body))).toEqual({ name: 'new' })
  })

  it('GET: query с повтором ключа и JSON, пустые поля не отправляются, тела нет', async () => {
    const fetch = mockFetch()

    await call(
      'Get',
      '/api/tree',
      { service: 'a b', ids: [1, 2], filter: { a: 1 }, tags: [{ b: 2 }], skip: null, off: undefined, head: null, opt: undefined },
      { service: 'query', ids: 'query', filter: 'query', tags: 'query', skip: 'query', off: 'query', head: 'header:X', opt: 'body' },
    )

    const [url, init] = firstCall(fetch)
    expect([...new URL(url, 'http://x').searchParams]).toEqual([
      ['service', 'a b'],
      ['ids', '1'],
      ['ids', '2'],
      ['filter', '{"a":1}'],
      ['tags', '{"b":2}'],
    ])
    expect(init.method).toBe('GET')
    expect(init.body).toBeUndefined()
    expect([...new Headers(init.headers)]).toEqual([])
  })

  it('GET с заполненным полем body — ошибка с именем поля, запроса нет', async () => {
    const fetch = mockFetch()

    await expect(call('Get', '/api/tree', { deep: false }, { deep: 'body' })).rejects.toThrow(/deep.*GET/)
    expect(fetch).not.toHaveBeenCalled()
  })

  it('null в body отправляется', async () => {
    const fetch = mockFetch()

    await call('Post', '/api/x', { title: null }, { title: 'body' })

    expect(JSON.parse(String(firstCall(fetch)[1].body))).toEqual({ title: null })
  })

  it('без аргументов нет ни тела, ни query; 204 — undefined', async () => {
    const fetch = mockFetch(204)

    expect(await call<void>('Post', '/api/service/reload')).toBeUndefined()

    expect(firstCall(fetch)[0]).toBe('/api/service/reload')
    expect(firstCall(fetch)[1].body).toBeUndefined()
  })

  it('незаполненный параметр пути — ошибка с именем поля', async () => {
    const fetch = mockFetch()

    await expect(call('Get', '/api/x/:id', { id: null }, { id: 'path' })).rejects.toThrow('no field id for /api/x/:id')
    await expect(call('Get', '/api/x/:id', { id: '1' }, { id: 'query' })).rejects.toThrow(/id/)
    expect(fetch).not.toHaveBeenCalled()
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

describe('call с ошибками полей', () => {
  it('400 с errors отдаёт список в HttpError.errors, message — первое сообщение', async () => {
    mockFetch(400, {
      errors: [
        { name: 'name', message: 'required' },
        { name: 'items[0].description', message: 'minimum length 3' },
      ],
    })

    const err = await call('Post', '/api/service', { name: '' }).catch((e: unknown) => e)

    expect(err).toBeInstanceOf(HttpError)
    expect((err as HttpError).status).toBe(400)
    expect((err as HttpError).message).toBe('required')
    expect((err as HttpError).errors).toEqual([
      { name: 'name', message: 'required' },
      { name: 'items[0].description', message: 'minimum length 3' },
    ])
  })

  it('ответ без errors даёт пустой список', async () => {
    mockFetch(409, { message: 'имя занято' })

    const err = await call('Post', '/api/service', { name: 'x' }).catch((e: unknown) => e)

    expect((err as HttpError).errors).toEqual([])
  })
})
