import { describe, expect, it } from 'vitest'
import type { TreeEndpoint, TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import { backLink } from './backLink'

const ep: TreeEndpoint = { id: 'ep', name: 'list', method: 'GET', path: '/items', full_path: '/api/items', draft: false,
  missing: [], request: [], response: [], default_name: false }

function tree(): TreeNode[] {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'shop', template: 'go', has_entities: true, has_controllers: true,
    has_fields: false, fixed: false,
    entities: [{ default_name: false, id: 'ent', name: 'product', attributes: [], m2m: false, relations: [] }],
    controllers: [{ default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [ep] }],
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
    expect(backLink(nodeOf('service'))).toEqual({ node: null, label: 'Сервисы' })
  })

  it('разделы «Контроллеры» и «Таблицы»: на сервис', () => {
    for (const kind of ['controllers', 'entities'] as const) {
      const back = backLink(nodeOf(kind))
      expect(back.label).toBe('shop')
      expect(back.node?.kind).toBe('service')
    }
  })

  it('контроллер — на «Контроллеры», endpoint — на контроллер, таблица — на «Таблицы»', () => {
    expect(backLink(nodeOf('controller')).label).toBe('Контроллеры')
    expect(backLink(nodeOf('endpoint')).label).toBe('item')
    expect(backLink(nodeOf('entity')).label).toBe('Таблицы')
  })
})
