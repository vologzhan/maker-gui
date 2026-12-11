import { describe, expect, it } from 'vitest'
import { createTitle, emptyValues, isReady, linkTableOptions, missingFields, type CreateKind, type CreateValues } from './createDialog'
import type { TreeNode } from './tree'

function values(change: Partial<CreateValues> = {}): CreateValues {
  return { ...emptyValues(), ...change }
}

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, name, path: [], menu: 'item', draft, missing: [], parent: null, children, data: null } as TreeNode
}

describe('готовность окна создания (№4, №16, №18)', () => {
  it('новое окно: имя и путь пустые, метод GET', () => {
    expect(emptyValues()).toEqual({ name: '', path: '', method: 'GET', links: ['', ''], template: '' })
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

  it('m2m без имени не готов, даже с двумя таблицами; с именем и двумя таблицами — готов', () => {
    expect(isReady('m2m', values({ links: ['post', 'tag'] }))).toBe(false)
    expect(isReady('m2m', values({ name: 'post_tag', links: ['post', ''] }))).toBe(false)
    expect(isReady('m2m', values({ name: 'post_tag', links: ['post', 'tag'] }))).toBe(true)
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
    const titles = (['controller', 'endpoint', 'entity', 'm2m', 'service'] as CreateKind[]).map(createTitle)
    expect(titles).toEqual(['Добавить контроллер', 'Добавить endpoint', 'Добавить таблицу', 'Связь many-to-many', 'Добавить сервис'])
  })
})

describe('linkTableOptions (FAQ 57)', () => {
  it('в выборе — записанные таблицы раздела, без черновиков', () => {
    const anchor = node('entities', 'Таблицы', [node('entity', 'post'), node('entity', 'tag'), node('entity', 'draft_one', [], true)])
    expect(linkTableOptions(anchor)).toEqual(['post', 'tag'])
  })
})
