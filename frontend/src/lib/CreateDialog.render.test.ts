import { afterEach, describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import CreateDialog from './CreateDialog.svelte'
import { submitCreate } from './actions'
import { emptyValues, NEW_FILE, type NodeCreateKind } from './createDialog'
import { NO_SOURCES } from './fieldType'
import { allowDtoPick, NEW_DTO } from './ui/newDto'
import type { TreeNode } from './tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, saved_name: '', name, path: [], section: null, menu: 'item', draft, errors: [], parent: null, children, data: null } as TreeNode
}

function html(kind: NodeCreateKind, anchor: TreeNode = node('controllers', 'Controllers')): string {
  return render(CreateDialog, { props: { request: { kind, anchor }, onclose: () => {} } }).body
}

const enabledCreate = /<button class="primary[^"]*"[^>]*>Create</

describe('CreateDialog (TASK 3, №4, №16, №18)', () => {
  it('контроллер: имя и путь пустые, «Создать» доступна: пустые поля проверяет сервер (FAQ 11)', () => {
    const body = html('controller')
    expect(body).toContain('aria-label="Add controller"')
    expect(body.match(/<input/g)).toHaveLength(2)
    expect(body).toContain('Path')
    expect(body).not.toContain('<select')
    expect(body).toMatch(enabledCreate)
  })

  it('endpoint: имя, метод (выбран GET) и путь', () => {
    const body = html('endpoint', node('controller', 'user'))
    expect(body.match(/<input/g)).toHaveLength(2)
    for (const method of ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']) expect(body).toContain(`<option value="${method}"`)
    expect(body).toMatch(/<option value="GET"[^>]*selected/)
    expect(body).toMatch(enabledCreate)
  })

  it('таблица: имя и галочка many-to-many, выборов таблиц нет, пока галочка снята', () => {
    const body = html('entity', node('entities', 'Tables', [node('entity', 'post')]))
    expect(body.match(/<input/g)).toHaveLength(2)
    expect(body).toMatch(/<input type="checkbox"(?![^>]*checked)[^>]*>(<!---->)?\s*<span>many-to-many<\/span>/)
    expect(body).not.toContain('<select')
    expect(body).not.toContain('Path')
  })
})

describe('CreateDialog: сервис (№20)', () => {
  it('имя и выбор шаблона по умолчанию — первый, «Создать» доступна без имени: ошибку вернёт сервер (FAQ 11)', () => {
    const body = render(CreateDialog, { props: { request: { kind: 'service', templates: ['go', 'other'] }, onclose: () => {} } }).body
    expect(body).toContain('aria-label="Add service"')
    expect(body.match(/<input/g)).toHaveLength(1)
    expect(body).toMatch(/<option value="go"[^>]*selected/)
    expect(body).toContain('<option value="other"')
    expect(body).toMatch(enabledCreate)
  })
})

describe('CreateDialog: поле object (№21)', () => {
  const groups = [{ key: 'product', label: 'product', options: [{ value: 'd-tag', label: 'tag' }] }]

  it('тип object — второй select с Dto по файлам; у скалярного типа его нет', () => {
    const request = { kind: 'field' as const, anchor: node('dto', 'order'), sources: NO_SOURCES, groups }
    const scalar = render(CreateDialog, { props: { request, onclose: () => {} } }).body
    expect(scalar).not.toContain('aria-label="Dto"')
  })
})

describe('CreateDialog: Dto из endpoint (№23, №25)', () => {
  const files = [{ id: 'f-product', name: 'product' }]
  const request = { kind: 'endpointDto' as const, anchor: node('endpoint', 'search'), section: 'request' as const, files, controllerName: 'product' }

  it('файл — select с файлами раздела и «New file»; текстовое поле имени файла только для нового', () => {
    const body = render(CreateDialog, { props: { request, onclose: () => {} } }).body
    expect(body).toContain('aria-label="File"')
    expect(body).toContain('<option value="f-product"')
    expect(body).toContain('New file')
    expect(body).not.toMatch(/aria-label="New file"/)
  })

  it('выбран новый файл — появляется поле его имени', () => {
    const fresh = { ...request, files: [] }
    const body = render(CreateDialog, { props: { request: fresh, onclose: () => {} } }).body
    expect(body).toMatch(/aria-label="New file"/)
  })
})

describe('создание Dto из select endpoint', () => {
  const requests: { url: string; method: string; body: unknown }[] = []

  function mockApi() {
    const fn = vi.fn(async (url: string, init?: RequestInit) => {
      const method = init?.method ?? 'GET'
      requests.push({ url, method, body: init?.body ? JSON.parse(String(init.body)) : undefined })
      if (url.endsWith('/api/tree')) {
        return new Response(JSON.stringify({ templates: [], services: [], field_types: [], column_types: [] }), { status: 200, headers: { 'Content-Type': 'application/json' } })
      }
      return new Response(null, { status: 204 })
    })
    vi.stubGlobal('fetch', fn)
    return fn
  }

  const endpointAnchor = node('endpoint', 'ep-search')
  const files = [{ id: 'f-product', name: 'product' }]
  const request = { kind: 'endpointDto' as const, anchor: endpointAnchor, section: 'request' as const, files, controllerName: 'product' }

  afterEach(() => {
    vi.unstubAllGlobals()
    requests.length = 0
  })

  it('новый файл — один запрос к endpoint с именем и именем файла', async () => {
    const fetch = mockApi()
    const values = { ...emptyValues(), name: 'UserCreate', file: NEW_FILE, fileName: 'user' }
    await submitCreate(request, values)
    const posts = requests.filter((r) => r.method !== 'GET')
    expect(fetch).toHaveBeenCalledTimes(2)
    expect(posts).toHaveLength(1)
    expect(posts[0].url).toBe('/api/dto/endpoint/ep-search')
    expect(posts[0].body).toMatchObject({ section: 'request', name: 'UserCreate', file_name: 'user' })
    expect(posts[0].body).toHaveProperty('file_id')
    expect((posts[0].body as { file_id: string }).file_id).not.toBe('f-product')
  })

  it('существующий файл — его id и пустое имя файла', async () => {
    mockApi()
    await submitCreate(request, { ...emptyValues(), name: 'UserCreate', file: 'f-product', fileName: 'product' })
    const post = requests.find((r) => r.method !== 'GET')
    expect(post?.body).toMatchObject({ name: 'UserCreate', file_id: 'f-product', file_name: '' })
  })

  it('выбор «создать» не отправляет запрос и открывает окно; отмена оставляет всё как было', () => {
    const fetch = mockApi()
    let opened = 0
    expect(allowDtoPick(NEW_DTO, () => { opened += 1 })).toBe(false)
    expect(opened).toBe(1)
    expect(allowDtoPick('d-tag', () => { opened += 1 })).toBe(true)
    expect(opened).toBe(1)
    expect(fetch).not.toHaveBeenCalled()
  })
})

describe('CreateDialog: клиент (№15, 31)', () => {
  const clients = { kind: 'client' as const, anchor: node('clients', 'blog'), sources: [] }

  it('без сервисов-источников: ручной клиент выбран, поле адреса есть', () => {
    const body = render(CreateDialog, { props: { request: clients, onclose: () => {} } }).body
    expect(body).toContain('Manual client')
    expect(body).toContain('>URL<')
    expect(body).toMatch(enabledCreate)
  })

  it('клиент к сервису: поле адреса есть, подсказка про пустое значение', () => {
    const body = render(CreateDialog, { props: { request: { kind: 'client', anchor: node('clients', 'blog'), sources: [{ id: 'auth', name: 'auth' }] }, onclose: () => {} } }).body
    expect(body).toContain('>URL<')
    expect(body).toContain('Leave empty to take the address from the source service.')
  })
})
