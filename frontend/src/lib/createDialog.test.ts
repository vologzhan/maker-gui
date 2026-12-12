import { describe, expect, it } from 'vitest'
import { createTitle, emptyValues, withLink, withName, isReady, linkTableOptions, missingFields, type CreateKind, type CreateValues } from './createDialog'
import type { TreeNode } from './tree'

function values(change: Partial<CreateValues> = {}): CreateValues {
  return { ...emptyValues(), ...change }
}

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, name, path: [], menu: 'item', draft, missing: [], parent: null, children, data: null } as TreeNode
}

describe('готовность окна создания (№4, №16, №18)', () => {
  it('новое окно: имя и путь пустые, метод GET', () => {
    expect(emptyValues()).toEqual({ name: '', path: '', method: 'GET', m2m: false, links: ['', ''], template: '' })
  })

  it('сервис: без имени не готов, с именем готов; шаблон по умолчанию — первый из списка (№20)', () => {
    expect(isReady('service', emptyValues(['go', 'other']))).toBe(false)
    expect(missingFields('service', emptyValues(['go', 'other']))).toEqual(['name'])
    expect(emptyValues(['go', 'other']).template).toBe('go')
    expect(isReady('service', values({ name: 'shop', template: 'go' }))).toBe(true)
    expect(isReady('service', values({ name: 'shop', template: '' }))).toBe(false)
  })

  it('endpoint с пустым путём готов: путь необязательный (FAQ 26)', () => {
    expect(isReady('endpoint', values({ name: 'get', method: 'GET' }))).toBe(true)
    expect(missingFields('endpoint', values({ name: 'get', method: 'GET' }))).toEqual([])
    expect(isReady('endpoint', values({ name: 'get', method: 'GET', path: '/one' }))).toBe(true)
  })

  it('endpoint без имени не готов, даже с путём (FAQ 26)', () => {
    expect(isReady('endpoint', values({ method: 'GET', path: '/one' }))).toBe(false)
    expect(missingFields('endpoint', values({ method: 'GET' }))).toEqual(['name'])
  })

  it('endpoint без метода не готов', () => {
    expect(isReady('endpoint', values({ name: 'get', method: '', path: '/one' }))).toBe(false)
  })

  it('таблица с галочкой m2m: нужны имя и две таблицы; без галочки таблицы не нужны', () => {
    expect(isReady('entity', values({ m2m: true, links: ['post', 'tag'] }))).toBe(false)
    expect(isReady('entity', values({ m2m: true, name: 'post_tag', links: ['post', ''] }))).toBe(false)
    expect(missingFields('entity', values({ m2m: true, name: 'post_tag' }))).toEqual(['links'])
    expect(isReady('entity', values({ m2m: true, name: 'post_tag', links: ['post', 'tag'] }))).toBe(true)
    expect(isReady('entity', values({ name: 'post', links: ['post', ''] }))).toBe(true)
  })

  it('имя по умолчанию следует за выбранными таблицами, пока не изменено вручную', () => {
    const first = withLink(values({ m2m: true }), 0, 'post')
    expect(first.name).toBe('post')
    const both = withLink(first, 1, 'tag')
    expect(both).toMatchObject({ name: 'post_tag', links: ['post', 'tag'] })
    expect(withLink(both, 1, 'user').name).toBe('post_user')
    expect(withLink({ ...both, name: 'custom' }, 1, 'user').name).toBe('custom')
  })

  it('контроллер требует имя и путь, таблица — только имя', () => {
    expect(missingFields('controller', values())).toEqual(['name', 'path'])
    expect(isReady('controller', values({ name: 'user', path: '/api/user' }))).toBe(true)
    expect(missingFields('entity', values())).toEqual(['name'])
    expect(isReady('entity', values({ name: 'user' }))).toBe(true)
  })

  it('пробелы — тоже пусто', () => {
    expect(isReady('entity', values({ name: '   ' }))).toBe(false)
  })

  it('заголовок окна по виду', () => {
    const titles = (['controller', 'endpoint', 'entity', 'service'] as CreateKind[]).map(createTitle)
    expect(titles).toEqual(['Add controller', 'Add endpoint', 'Add table', 'Add service'])
  })
})

describe('linkTableOptions (FAQ 57)', () => {
  it('в выборе — записанные таблицы раздела, без черновиков', () => {
    const anchor = node('entities', 'Tables', [node('entity', 'post'), node('entity', 'tag'), node('entity', 'draft_one', [], true)])
    expect(linkTableOptions(anchor)).toEqual(['post', 'tag'])
  })
})

describe('окно создания: путь следует за именем (общее правило follow.ts)', () => {
  it('контроллер: пустой путь заполняется при вводе имени и следует за ним посимвольно', () => {
    let v = withName('controller', emptyValues(), 'u')
    expect(v.path).toBe('/api/u')
    v = withName('controller', v, 'user_p')
    expect(v).toMatchObject({ name: 'user_p', path: '/api/user-p' })
  })

  it('контроллер: стёртое имя очищает выведенный путь, введённый вручную путь сохраняется', () => {
    expect(withName('controller', values({ name: 'user', path: '/api/user' }), '').path).toBe('')
    expect(withName('controller', values({ name: 'user', path: '/v1/users' }), 'users').path).toBe('/v1/users')
  })

  it('endpoint: пустой путь остаётся пустым (FAQ 26), выведенный из имени — следует', () => {
    expect(withName('endpoint', emptyValues(), 'get').path).toBe('')
    expect(withName('endpoint', values({ name: 'get', path: '/get' }), 'get_all').path).toBe('/get-all')
  })

  it('таблица: путь не трогается', () => {
    expect(withName('entity', values({ path: '' }), 'user').path).toBe('')
  })
})
