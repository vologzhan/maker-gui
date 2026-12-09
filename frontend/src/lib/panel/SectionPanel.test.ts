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

describe('SectionPanel: список детей, «+ …» и удаление в строке (FAQ 11)', () => {
  it('показывает таблицы, кнопку «+ Таблица» и удаление в строке', () => {
    const html = render(SectionPanel, { props: { node: entitiesSection() } }).body
    expect(html).toContain('product')
    expect(html).toContain('+ Таблица')
    expect(html).toContain('Удалить')
  })
})
