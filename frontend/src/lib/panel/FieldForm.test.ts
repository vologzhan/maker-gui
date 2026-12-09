import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeField, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import FieldForm from './FieldForm.svelte'

function fieldNode(f: TreeField) {
  const svc: TreeService = {
    id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [],
    controllers: [{
      id: 'ctl', name: 'item', path: '/api/item', dtos: [],
      endpoints: [{
        id: 'ep', name: 'list', method: 'Get', path: '', full_path: '/api/item', draft: false, missing: [],
        request: [], response: [f],
      }],
    }],
  }
  const node = flatten(buildTree({ templates: [], services: [svc] })).find((n) => n.id === f.id)
  if (!node) throw new Error('нет узла поля')
  return node
}

const base: TreeField = {
  id: 'f', name: 'items', type: '', array: true, optional: false, source: '', draft: false, missing: [], error: '',
}

describe('FieldForm', () => {
  it('показывает, почему тип поля пуст: тип в коде не распознан', () => {
    const error = "field 'items': unknown type 'Controller'"
    const html = render(FieldForm, { props: { node: fieldNode({ ...base, error }) } }).body
    expect(html).toContain('unknown type')
  })

  it('без ошибки блока ошибки нет', () => {
    const html = render(FieldForm, { props: { node: fieldNode(base) } }).body
    expect(html).not.toContain('role="alert"')
  })
})
