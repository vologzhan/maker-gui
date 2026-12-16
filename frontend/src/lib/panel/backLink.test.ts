import { describe, expect, it } from 'vitest'
import type { TreeEndpoint, TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import { backLink } from './backLink'

const ep: TreeEndpoint = { retries: null, source_id: null, timeout_ms: null, id: 'ep', saved_name: '', name: 'list', method: 'GET', path: '/items', full_path: '/api/items', draft: false,
  errors: [], request_id: null, response_id: null, }

function tree(): TreeNode[] {
  const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'shop', template: 'go', has_entities: true, has_api: true, requests: [], responses: [],
    fixed: false,
    entities: [{ draft: false, errors: [], id: 'ent', saved_name: '', name: 'product', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }],
    controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'item', path: '/api/item', endpoints: [ep] }],
  }
  const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }
  return flatten(buildTree(data))
}

function nodeOf(kind: TreeNode['kind']): TreeNode {
  const node = tree().find((n) => n.kind === kind)
  if (!node) throw new Error(`нет узла ${kind}`)
  return node
}

describe('backLink: стрелка назад (TASK 2, FAQ 6)', () => {
  it('сервис: на главную «Сервисы»', () => {
    const back = backLink(nodeOf('service'))
    expect(back.label).toBe('Services')
    expect(back.node?.kind).toBe('services')
  })

  it('раздел «Таблицы» — на сервис; «Контроллеры» — на раздел API', () => {
    expect(backLink(nodeOf('entities')).node?.kind).toBe('service')
    expect(backLink(nodeOf('controllers')).label).toBe('API')
    expect(backLink(nodeOf('controllers')).node?.kind).toBe('api')
  })

  it('контроллер — на «Контроллеры», endpoint — на контроллер, таблица — на «Таблицы»', () => {
    expect(backLink(nodeOf('controller')).label).toBe('Controllers')
    expect(backLink(nodeOf('endpoint')).label).toBe('item')
    expect(backLink(nodeOf('entity')).label).toBe('Tables')
  })
})
