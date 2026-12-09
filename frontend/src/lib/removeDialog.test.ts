import { describe, expect, it } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'
import { removeDialog } from './removeDialog'
import { buildTree, flatten, type TreeNode } from './tree'

const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
  id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_controllers: true,
  has_fields: true, route_paths: true, shared_types: true, fixed: false,
  entities: [{ default_name: false, id: 'ent', name: 'user', attributes: [] }],
  controllers: [{ default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [],
    endpoints: [{ default_name: false, id: 'ep', name: 'list', method: 'GET', path: '', full_path: '/api/item', draft: false, missing: [], request: [], response: [] }],
  }],
}
const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [svc] }

function nodeOf(kind: TreeNode['kind']): TreeNode {
  const node = flatten(buildTree(data)).find((n) => n.kind === kind)
  if (!node) throw new Error(`нет узла ${kind}`)
  return node
}

describe('removeDialog', () => {
  it('сервис: требует ввод имени и показывает счётчик (FAQ 8)', () => {
    const dlg = removeDialog(nodeOf('service'), 3)
    expect(dlg.requireName).toBe('maker-gui')
    expect(dlg.label).toBe('Удалить сервис')
    expect(dlg.text).toContain('3')
  })

  it('группа контроллеров: подписи и текст про группу (FAQ 11)', () => {
    const dlg = removeDialog(nodeOf('controller'), 1)
    expect(dlg.label).toBe('Удалить группу контроллеров')
    expect(dlg.title).toContain('Удалить группу контроллеров')
    expect(dlg.text).toContain('Группа контроллеров')
    expect(dlg.requireName).toBeNull()
  })

  it('endpoint и таблица: своя подпись, без ввода имени', () => {
    expect(removeDialog(nodeOf('endpoint'), 0).label).toBe('Удалить endpoint')
    expect(removeDialog(nodeOf('entity'), 0).label).toBe('Удалить таблицу')
    expect(removeDialog(nodeOf('entity'), 0).requireName).toBeNull()
  })
})
