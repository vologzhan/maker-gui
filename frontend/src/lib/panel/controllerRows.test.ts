import { describe, expect, it } from 'vitest'
import type { TreeController, TreeEndpoint, TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import { endpointRows, groupRows } from './controllerRows'

const ep = (id: string, name: string, path: string): TreeEndpoint => ({ default_name: false,
  id, name, method: 'Get', path, full_path: `/api/${name}${path}`, draft: false, missing: [], request: [], response: [],
})

function controller(id: string, path: string, endpoints: TreeEndpoint[]): TreeController {
  return { default_name: false, id, name: id, path, dtos: [], endpoints }
}

function sectionNode(controllers: TreeController[]): TreeNode {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
    has_fields: false, route_paths: false, shared_types: false, fixed: false, entities: [], controllers,
  }
  const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }
  const section = flatten(buildTree(data)).find((n) => n.kind === 'controllers')
  if (!section) throw new Error('нет раздела контроллеров')
  return section
}

describe('groupRows', () => {
  it('две группы: пути групп и строки endpoint с методом GET и полным путём', () => {
    const section = sectionNode([
      controller('items', '/api/items', [ep('list', 'items', '/list')]),
      controller('users', '/api/users', [ep('get', 'users', '/{id}')]),
    ])
    const rows = groupRows(section)
    expect(rows.map((r) => r.path)).toEqual(['/api/items', '/api/users'])
    expect(endpointRows(rows[0].node)).toEqual([expect.objectContaining({ name: 'items', method: 'GET', path: '/api/items/list' })])
    expect(endpointRows(rows[1].node)[0].path).toBe('/api/users/{id}')
  })

  it('группа без endpoint — пустой список строк', () => {
    const [row] = groupRows(sectionNode([controller('empty', '/api/empty', [])]))
    expect(endpointRows(row.node)).toEqual([])
  })
})
