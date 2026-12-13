import { describe, expect, it } from 'vitest'
import type { TreeController, TreeEndpoint, TreeEntity, TreeGet, TreeService } from '../api/response/tree'
import { buildTree, flatten, type TreeNode } from './tree'
import { pageTitle } from './pageTitle'

const entity: TreeEntity = { draft: false, errors: [], id: 'ent', saved_name: '', name: 'users', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }
const endpoint: TreeEndpoint = {
  id: 'ep', saved_name: '', name: 'GetUser', method: 'Get', path: '/x', full_path: '/api/user/x', draft: false, errors: [],
  request: [], response: [], 
}
const controller: TreeController = { draft: false, errors: [], id: 'ctl', saved_name: '', name: 'user', path: '/api/user', endpoints: [endpoint], dtos: [], }
const service: TreeService = { draft: false, errors: [],
  id: 'svc', name: 'catalog', template: 'go', has_entities: true, has_controllers: true, has_fields: false,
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
    expect(pageTitle(node('catalog', 'controllers', 'user', 'GetUser'))).toBe('GetUser — user — catalog')
  })

  it('контроллер: раздел «Контроллеры» — прямой родитель', () => {
    expect(pageTitle(node('catalog', 'controllers', 'user'))).toBe('user — Controllers — catalog')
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
