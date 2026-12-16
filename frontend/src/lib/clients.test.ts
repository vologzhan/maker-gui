import { describe, expect, it } from 'vitest'
import type { TreeClient, TreeDto, TreeDtoFile, TreeEndpoint, TreeField, TreeService } from '../api/response/tree'
import { buildTree, flatten } from './tree'
import type { TreeGet } from '../api/response/tree'
import { checkOf, clientBody, clientDtos, clientEndpointOf, clientSources, controllerItems, endpointSettingsBody, optionalNumber, refreshButton, wholeNumberError, selectedEndpointIds, sourceService } from './clients'

function field(id: string, name: string, extra: Partial<TreeField> = {}): TreeField {
  return { id, name, saved_name: name, type: 'string', array: false, optional: false, header: '', draft: false, errors: [],
    from_path: false, from_header: false, from_body: true, from_query: false, dto_id: null, source_id: null, ...extra }
}

function dto(id: string, name: string, fields: TreeField[], draft = false): TreeDto {
  return { id, name, saved_name: name, fields, draft, errors: [], source_id: null }
}

function file(id: string, dtos: TreeDto[]): TreeDtoFile {
  return { id, name: id, saved_name: id, dtos, draft: false, errors: [] }
}

function endpoint(id: string, extra: Partial<TreeEndpoint> = {}): TreeEndpoint {
  return { id, name: id, saved_name: id, method: 'GET', path: '/', full_path: '/', draft: false, request_id: null, response_id: null, errors: [],
    source_id: null, timeout_ms: null, retries: null, ...extra }
}

function service(id: string, extra: Partial<TreeService> = {}): TreeService {
  return { id, name: id, saved_name: id, template: 'go', has_entities: false, has_api: true, fixed: false, entities: [], controllers: [],
    migration: null, has_migrations: false, has_docker: false, draft: false, errors: [], requests: [], responses: [],
    has_clients: false, clients: [], ...extra }
}

function client(id: string, extra: Partial<TreeClient> = {}): TreeClient {
  return { id, name: id, saved_name: id, source: 'shop', source_id: 'shop', url: '', timeout_ms: 10000, retries: 0, endpoints: [], requests: [],
    responses: [], stale: [], draft: false, errors: [], ...extra }
}

function roots(services: TreeService[]) {
  const data: TreeGet = { templates: [], services, field_types: [], column_types: [] }
  return buildTree(data)
}

describe('clientSources (№25, 35)', () => {
  it('сервисы с API, кроме текущего, уже подключённых и незаписанных; maker-gui не источник', () => {
    const self = service('blog', { has_clients: true, clients: [client('c', { source_id: 'shop' })] })
    const tree = roots([
      self,
      service('shop'),
      service('auth'),
      service('draftless', { draft: true }),
      service('noapi', { has_api: false }),
      service('maker-gui', { fixed: true }),
    ])
    const blog = flatten(tree).find((n) => n.id === 'blog')!
    expect(clientSources(tree, blog)).toEqual([{ id: 'auth', name: 'auth' }])
  })
})

describe('выбор endpoint (№17)', () => {
  it('состояние контроллера: все, часть, ничего', () => {
    const eps = [endpoint('a'), endpoint('b')]
    expect(checkOf(eps, new Set(['a', 'b']))).toBe('all')
    expect(checkOf(eps, new Set(['a']))).toBe('some')
    expect(checkOf(eps, new Set())).toBe('none')
  })

  it('галочка контроллера — один набор пунктов на все его endpoint, черновики не входят', () => {
    const eps = [endpoint('a'), endpoint('b'), endpoint('d', { draft: true })]
    expect(controllerItems(eps, true)).toEqual([
      { id: 'a', selected: true },
      { id: 'b', selected: true },
    ])
    expect(controllerItems(eps, false)[0]).toEqual({ id: 'a', selected: false })
  })

  it('отмечены endpoint клиента по source_id', () => {
    const c = client('c', { endpoints: [endpoint('mine', { source_id: 'a' })] })
    expect([...selectedEndpointIds(c)]).toEqual(['a'])
  })
})

describe('поля Dto (№19, 20, 21, 37, 39)', () => {
  const shop = service('shop', {
    controllers: [{ id: 'ctl', name: 'user', saved_name: 'user', path: '', draft: false, errors: [], endpoints: [
      endpoint('ep', { request_id: 'req', response_id: 'res' }),
      endpoint('other', { request_id: 'other-dto' }),
      endpoint('unwritten', { draft: true, request_id: 'draft-dto' }),
    ] }],
    requests: [file('f1', [
      dto('req', 'UserIn', [field('name', 'name'), field('id', 'id', { from_path: true }), field('addr', 'addr', { dto_id: 'addr-dto' })]),
      dto('other-dto', 'Other', [field('x', 'x')]),
      dto('draft-dto', 'Draft', [field('y', 'y')], true),
    ])],
    responses: [file('f2', [
      dto('res', 'UserOut', []),
      dto('addr-dto', 'Address', [field('street', 'street'), field('self', 'self', { dto_id: 'addr-dto' })]),
    ])],
  })

  it('показываются только Dto выбранных endpoint, по одному разу, в порядке источника', () => {
    const c = client('c', { endpoints: [endpoint('mine', { source_id: 'ep' })] })
    const blocks = clientDtos(shop, c)
    expect(blocks.map((b) => b.dto.name)).toEqual(['UserIn', 'UserOut'])
  })

  it('поле path отмечено и неактивно; снятое поле — не отмечено', () => {
    const c = client('c', { endpoints: [endpoint('mine', { source_id: 'ep' })] })
    const [userIn] = clientDtos(shop, c)
    const [name, id] = userIn.rows
    expect(id).toMatchObject({ checked: true, locked: true })
    expect(name).toMatchObject({ checked: false, locked: false })
  })

  it('поле, которое есть в клиенте, отмечено по source_id', () => {
    const c = client('c', {
      endpoints: [endpoint('mine', { source_id: 'ep' })],
      requests: [{ id: 'f1', name: 'f1', saved_name: 'f1', draft: false, errors: [], dtos: [dto('req', 'UserIn', [field('mine-name', 'name', { source_id: 'name' })])] }],
    })
    const [userIn] = clientDtos(shop, c)
    expect(userIn.rows[0]).toMatchObject({ checked: true, locked: false })
  })

  it('вложенные поля не показываются под невыбранным полем-родителем (замечание 4)', () => {
    const c = client('c', { endpoints: [endpoint('mine', { source_id: 'ep' })] })
    const [userIn] = clientDtos(shop, c)
    expect(userIn.rows[2]).toMatchObject({ checked: false })
    expect(userIn.rows[2].nested).toEqual([])
  })

  it('вложенный Dto виден под отмеченным полем, которое на него ссылается, и цикл не зацикливается', () => {
    const c = client('c', {
      endpoints: [endpoint('mine', { source_id: 'ep' })],
      requests: [{ id: 'f1', name: 'f1', saved_name: 'f1', draft: false, errors: [], dtos: [dto('req', 'UserIn', [field('mine-addr', 'addr', { source_id: 'addr' })])] }],
    })
    const [userIn] = clientDtos(shop, c)
    const addr = userIn.rows[2]
    expect(addr).toMatchObject({ checked: true })
    expect(addr.nested.map((r) => r.field.name)).toEqual(['street', 'self'])
    expect(addr.nested[1].nested.map((r) => r.field.name)).toEqual([])
  })

  it('незаписанный endpoint и незаписанный Dto не показываются', () => {
    const c = client('c', { endpoints: [endpoint('mine', { source_id: 'unwritten' })] })
    expect(clientDtos(shop, c)).toEqual([])
  })
})

describe('настройки клиента', () => {
  it('тело записи без версии и выбора; имя — сохранённое', () => {
    const c = client('c', { saved_name: 'blog-client', name: 'draft', url: 'http://x', timeout_ms: 5, retries: 2 })
    expect(clientBody(c, { url: 'http://y' })).toEqual({ id: 'c', name: 'blog-client', url: 'http://y', timeout_ms: 5, retries: 2 })
  })

  it('кнопка обновления видна при устаревшем клиенте и неактивна без источника', () => {
    expect(refreshButton(client('c', { stale: [{ kind: 'endpoint', change: 'removed', text: 'x' }] }))).toEqual({ visible: true, disabled: false })
    expect(refreshButton(client('c'))).toEqual({ visible: false, disabled: false })
    expect(refreshButton(client('c', { source_id: null, stale: [{ kind: 'service', change: 'removed', text: 'x' }] }))).toEqual({ visible: true, disabled: true })
  })

  it('источник по id; не найден — undefined', () => {
    const tree = roots([service('shop')])
    expect(sourceService(tree, 'shop')?.name).toBe('shop')
    expect(sourceService(tree, 'gone')).toBeUndefined()
  })
})

describe('метод клиента — настройки (№40, 43)', () => {
  it('метод клиента находится по id endpoint источника', () => {
    const c = client('c', { endpoints: [endpoint('mine', { source_id: 'a' })] })
    expect(clientEndpointOf(c, 'a')?.id).toBe('mine')
    expect(clientEndpointOf(c, 'b')).toBeUndefined()
  })

  it('пустое поле — undefined, число — число', () => {
    expect(optionalNumber('')).toBeUndefined()
    expect(optionalNumber('  ')).toBeUndefined()
    expect(optionalNumber('3000')).toBe(3000)
  })

  it('тело настроек: id метода клиента, текущие значения и новое значение', () => {
    const m = endpoint('mine', { source_id: 'a', method: 'POST', path: '/u', timeout_ms: 3000, retries: 2 })
    expect(endpointSettingsBody(m, { timeout_ms: 500 })).toEqual(expect.objectContaining({ id: 'mine', method: 'POST', path: '/u', timeout_ms: 500, retries: 2 }))
  })
})

describe('Timeout и Retries: целое число до отправки (замечание 5)', () => {
  it('обязательное поле: пусто, «abc» и «1.5» — ошибка, целое и отрицательное уходят дальше', () => {
    expect(wholeNumberError('', false)).not.toBeNull()
    expect(wholeNumberError('abc', false)).not.toBeNull()
    expect(wholeNumberError('1.5', false)).not.toBeNull()
    expect(wholeNumberError(' 10 ', false)).toBeNull()
    expect(wholeNumberError('-1', false)).toBeNull()
  })

  it('настройка метода: пустое поле — значение клиента, а не ошибка; «abc» и «1.5» — ошибка', () => {
    expect(wholeNumberError('', true)).toBeNull()
    expect(wholeNumberError('abc', true)).not.toBeNull()
    expect(wholeNumberError('1.5', true)).not.toBeNull()
    expect(wholeNumberError('3', true)).toBeNull()
  })
})
