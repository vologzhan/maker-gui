import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeController, TreeField, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import ControllerForm from './ControllerForm.svelte'

const f = (id: string, name: string): TreeField => ({ default_name: false,
  id, name, type: 'string', array: false, optional: false, source: '', draft: false, missing: [], error: '',
})

function controllerNode(has_fields: boolean, template = 'maker', endpoints: TreeController['endpoints'] = []) {
  const ctl: TreeController = { default_name: false,
    id: 'ctl', name: 'item', path: '/api/item',
    endpoints,
    dtos: [{ default_name: false, id: 'dto', name: 'ItemDto', fields: [f('a', 'title'), f('b', 'count')] }],
  }
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'svc', template, has_entities: false, has_controllers: true,
    has_fields, route_paths: true, shared_types: true, fixed: true, entities: [], controllers: [ctl],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ctl')
  if (!node) throw new Error('нет узла контроллера')
  return node
}

describe('ControllerForm: типы DTO', () => {
  it('у контроллера maker есть раздел и блок типа с таблицей полей без источника', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).toContain('Типы DTO')
    expect(html).toContain('ItemDto')
    expect(html.match(/<table/g)?.length).toBe(1)
    expect(html).not.toContain('Источник')
  })

  it('у контроллера go раздела нет (FAQ 13)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(false, 'go') } }).body
    expect(html).not.toContain('Типы DTO')
  })
})

describe('ControllerForm: endpoint и удаление (FAQ 11)', () => {
  const ep = { default_name: false, id: 'ep', name: 'list', method: 'Get', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }

  it('список endpoint, «+ Endpoint» и «Удалить группу контроллеров»', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true, 'maker', [ep]) } }).body
    expect(html).toContain('list')
    expect(html).toContain('+ Endpoint')
    expect(html).toContain('Удалить группу контроллеров')
  })

  it('заголовок вкладки — «Группа контроллеров», кнопка удаления сразу под ним (TASK 13, 14)', () => {
    const html = render(ControllerForm, { props: { node: controllerNode(true) } }).body
    expect(html).toMatch(/<h2>Группа контроллеров<\/h2>(?:\s*<[^>]+>)*\s*Удалить группу контроллеров/)
  })
})
