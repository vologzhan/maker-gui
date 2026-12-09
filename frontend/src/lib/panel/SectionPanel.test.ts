import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import SectionPanel from './SectionPanel.svelte'

function entitiesSection(): TreeNode {
  const ent: TreeEntity = { default_name: false, id: 'ent', name: 'product', attributes: [] }
  const svc: TreeService = { default_name: false, has_migrations: true, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
    has_fields: false, route_paths: false, shared_types: false, fixed: false, entities: [ent], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'entities')
  if (!section) throw new Error('нет раздела таблиц')
  return section
}

function controllersSection(): TreeNode {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
    has_fields: false, route_paths: false, shared_types: false, fixed: false, entities: [], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
  if (!section) throw new Error('нет раздела контроллеров')
  return section
}

describe('SectionPanel: группы с endpoint (TASK 17, 18, 21, 22, FAQ 9)', () => {
  it('у каждой группы путь, строка endpoint «имя · метод · путь» и «+ Endpoint»', () => {
    const ep = { default_name: false, id: 'ep', name: 'list', method: 'post', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }
    const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
      has_fields: false, route_paths: false, shared_types: false, fixed: false, entities: [],
      controllers: [{ default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [ep] }],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = render(SectionPanel, { props: { node: section } }).body
    expect(html).toContain('/api/item')
    expect(html).toContain('list · POST · /api/item/list')
    expect(html).toContain('+ Endpoint')
  })
})

describe('SectionPanel: заголовок раздела групп контроллеров (TASK 20, FAQ 11)', () => {
  it('заголовок — «Группы контроллеров», а не имя узла дерева', () => {
    const html = render(SectionPanel, { props: { node: controllersSection() } }).body
    expect(html).toContain('<h2>Группы контроллеров</h2>')
    expect(html).toContain('+ Группа контроллеров')
  })
})

describe('SectionPanel: список детей, «+ …» и удаление в строке (FAQ 11)', () => {
  it('показывает таблицы, кнопку «+ Таблица» и удаление в строке', () => {
    const html = render(SectionPanel, { props: { node: entitiesSection() } }).body
    expect(html).toContain('product')
    expect(html).toContain('+ Таблица')
    expect(html).toContain('Удалить')
  })
})
