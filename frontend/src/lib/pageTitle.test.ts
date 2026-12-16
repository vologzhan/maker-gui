import { describe, expect, it } from 'vitest'
import type { TreeController, TreeEndpoint, TreeEntity, TreeGet, TreeService } from '../api/response/tree'
import { buildTree, flatten, type TreeNode } from './tree'
import { pageTitle } from './pageTitle'

const entity: TreeEntity = { draft: false, errors: [], id: 'ent', saved_name: '', name: 'users', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }
const endpoint: TreeEndpoint = { retries: null, source_id: null, timeout_ms: null, 
  id: 'ep', saved_name: '', name: 'GetUser', method: 'Get', path: '/x', full_path: '/api/user/x', draft: false, errors: [],
  request_id: null, response_id: null, 
}
const controller: TreeController = { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'user', path: '/api/user', endpoints: [endpoint], }
const service: TreeService = { clients: [], has_clients: false, draft: false, errors: [],
  id: 'svc', name: 'catalog', template: 'go', has_entities: true, has_api: true, requests: [], responses: [],
  fixed: false, entities: [entity], controllers: [controller], migration: null, has_migrations: false, has_docker: false, saved_name: '',
}
const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [service] }

function node(...path: string[]): TreeNode {
  const hit = flatten(buildTree(data)).find((n) => n.path.join('/') === path.join('/'))
  if (!hit) throw new Error(`нет узла ${path.join('/')}`)
  return hit
}

describe('pageTitle', () => {
  it('таблица: имя — раздел — сервис', () => {
    expect(pageTitle(node('catalog', 'entities', 'users'))).toBe('users — Tables — catalog')
  })

  it('endpoint: раздел пропущен, т.к. контроллер — прямой родитель', () => {
    expect(pageTitle(node('catalog', 'api', 'controllers', 'user', 'GetUser'))).toBe('GetUser — user — catalog')
  })

  it('контроллер: раздел «Контроллеры» — прямой родитель', () => {
    expect(pageTitle(node('catalog', 'api', 'controllers', 'user'))).toBe('user — Controllers — catalog')
  })

  it('Dto: имя — файл — сервис, раздел Request пропущен', () => {
    const withDto: TreeService = { ...service, requests: [{ id: 'f', saved_name: '', name: 'user_profile', draft: false, errors: [],
      dtos: [{ source_id: null, id: 'd', saved_name: '', name: 'UserCreate', fields: [], draft: false, errors: [] }] }] }
    const nodes = flatten(buildTree({ ...data, services: [withDto] }))
    const dto = nodes.find((n) => n.kind === 'dto')!
    expect(pageTitle(dto)).toBe('UserCreate — user_profile — catalog')
  })

  it('сервис без выбранного узла — «Сервисы»', () => {
    expect(pageTitle(null)).toBe('Services')
  })

  it('корень «Services» — «Services»', () => {
    expect(pageTitle(node())).toBe('Services')
  })

  it('сам сервис — только его имя', () => {
    expect(pageTitle(node('catalog'))).toBe('catalog')
  })
})
