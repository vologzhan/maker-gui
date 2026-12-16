import { describe, expect, it } from 'vitest'
import { NO_SOURCES } from './fieldType'
import { createTitle, emptyValues, initialValues, NEW_FILE, withLink, withName, withSource, linkTableOptions, splitCreateErrors, type CreateKind, type CreateValues } from './createDialog'
import type { TreeNode } from './tree'

function values(change: Partial<CreateValues> = {}): CreateValues {
  return { ...emptyValues(), ...change }
}

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, saved_name: '', name, path: [], section: null, menu: 'item', draft, errors: [], parent: null, children, data: null } as TreeNode
}

describe('окно создания (№11, №18)', () => {
  it('новое окно: имя и путь пустые, метод GET', () => {
    expect(emptyValues()).toEqual({ name: '', path: '', method: 'GET', m2m: false, links: ['', ''], template: '', type: '', dtoId: '', file: '', fileName: '', source: '', url: '' })
  })

  it('клиент к сервису: по умолчанию первый источник, имя — его имя; смена источника меняет имя', () => {
    const sources = [{ id: 'auth', name: 'auth' }, { id: 'pay', name: 'pay' }]
    const first = initialValues({ kind: 'client', anchor: node('clients', 'blog'), sources }, [])
    expect(first).toMatchObject({ source: 'auth', name: 'auth' })
    expect(withSource(first, sources, 'pay')).toMatchObject({ source: 'pay', name: 'pay' })
  })

  it('имя по умолчанию следует за выбранными таблицами, пока не изменено вручную', () => {
    const first = withLink(values({ m2m: true }), 0, 'post')
    expect(first.name).toBe('post')
    const both = withLink(first, 1, 'tag')
    expect(both).toMatchObject({ name: 'post_tag', links: ['post', 'tag'] })
    expect(withLink(both, 1, 'user').name).toBe('post_user')
    expect(withLink({ ...both, name: 'custom' }, 1, 'user').name).toBe('custom')
  })

  it('заголовок окна по виду', () => {
    const titles = (['controller', 'endpoint', 'entity', 'service'] as CreateKind[]).map(createTitle)
    expect(titles).toEqual(['Add controller', 'Add endpoint', 'Add table', 'Add service'])
  })
})

describe('linkTableOptions (FAQ 57)', () => {
  it('в выборе — таблицы раздела, черновики тоже (№15); безымянный черновик — его id', () => {
    const anchor = node('entities', 'Tables', [node('entity', 'post'), node('entity', 'tag'), node('entity', 'draft_one', [], true)])
    expect(linkTableOptions(anchor)).toEqual(['post', 'tag', 'draft_one'])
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

describe('окно создания поля', () => {
  it('тип по умолчанию — первый из типов, Dto не выбран', () => {
    const request = { kind: 'field' as const, anchor: node('dto', 'tag'), sources: NO_SOURCES, groups: [] }
    expect(initialValues(request, ['object', 'int'])).toMatchObject({ type: 'object', dtoId: '' })
    expect(initialValues(request, []).type).toBe('')
  })
})

describe('окно создания Dto из endpoint', () => {
  const files = [{ id: 'f-product', name: 'product' }, { id: 'f-orders', name: 'orders' }]

  it('файл по умолчанию — с именем контроллера', () => {
    const request = { kind: 'endpointDto' as const, anchor: node('endpoint', 'search'), section: 'request' as const, files, controllerName: 'product' }
    expect(initialValues(request, [])).toMatchObject({ file: 'f-product', fileName: 'product' })
  })

  it('файла с именем контроллера нет — новый файл с этим именем', () => {
    const request = { kind: 'endpointDto' as const, anchor: node('endpoint', 'search'), section: 'request' as const, files: [], controllerName: 'product' }
    expect(initialValues(request, [])).toMatchObject({ file: NEW_FILE, fileName: 'product' })
  })
})

describe('splitCreateErrors: ошибка с confirm при создании не теряется (шаг 7)', () => {
  it('ошибка поля диалога — в полях, без confirm', () => {
    const split = splitCreateErrors([{ name: 'name', message: 'taken', confirm: false }])
    expect(split).toEqual({ fields: [{ name: 'name', message: 'taken', confirm: false }], form: undefined, confirms: [] })
  })

  it('ошибка с confirm — в confirms, даже если имя поля не из диалога', () => {
    const confirm = { name: 'request_id', message: 'Other services will change', confirm: true }
    const split = splitCreateErrors([confirm, { name: '', message: 'form', confirm: false }])
    expect(split.confirms).toEqual([confirm])
    expect(split.fields).toEqual([])
    expect(split.form?.message).toBe('form')
  })
})
