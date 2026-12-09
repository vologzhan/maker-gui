import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeController, TreeField, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import ControllerForm from './ControllerForm.svelte'

const f = (id: string, name: string): TreeField => ({
  id, name, type: 'string', array: false, optional: false, source: '', draft: false, missing: [], error: '',
})

function controllerNode(has_fields: boolean, template = 'maker') {
  const ctl: TreeController = {
    id: 'ctl', name: 'item', path: '/api/item',
    endpoints: [],
    dtos: [{ id: 'dto', name: 'ItemDto', fields: [f('a', 'title'), f('b', 'count')] }],
  }
  const svc: TreeService = {
    id: 'svc', name: 'svc', template, has_entities: false, has_controllers: true,
    has_fields, route_paths: true, shared_types: true, fixed: true, entities: [], controllers: [ctl],
  }
  const node = flatten(buildTree({ templates: [], services: [svc] })).find((n) => n.id === 'ctl')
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
