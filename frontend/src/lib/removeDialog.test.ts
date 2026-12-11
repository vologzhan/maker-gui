import { describe, expect, it } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'
import { columnRemoveDialog, dtoRemoveDialog, fieldRemoveDialog, removeDialog } from './removeDialog'
import { buildTree, flatten, type TreeNode } from './tree'

const svc: TreeService = { has_migrations: false, migration: null,
  id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_controllers: true,
  has_fields: true, fixed: false,
  entities: [{ id: 'ent', name: 'user', attributes: [], m2m: false, relations: [] }],
  controllers: [{ id: 'ctl', name: 'item', path: '/api/item', dtos: [],
    endpoints: [{ id: 'ep', name: 'list', method: 'GET', path: '', full_path: '/api/item', draft: false, missing: [], request: [], response: [] }],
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
    expect(dlg.title).toContain('Удалить сервис')
    expect(dlg.text).toContain('3')
  })

  it('контроллер: подписи и текст (FAQ 14)', () => {
    const dlg = removeDialog(nodeOf('controller'), 1)
    expect(dlg.title).toContain('Удалить контроллер')
    expect(dlg.text).toContain('Контроллер и его endpoint будут удалены.')
    expect(dlg.requireName).toBeNull()
  })

  it('endpoint и таблица: свой заголовок, без ввода имени', () => {
    expect(removeDialog(nodeOf('endpoint'), 0).title).toContain('Удалить endpoint')
    expect(removeDialog(nodeOf('entity'), 0).title).toContain('Удалить таблицу')
    expect(removeDialog(nodeOf('entity'), 0).requireName).toBeNull()
  })

  it('колонка, поле и тип DTO: заголовок с именем, у типа — счётчик полей (FAQ 7)', () => {
    expect(columnRemoveDialog('title').title).toBe('Удалить колонку «title»?')
    expect(fieldRemoveDialog('query').title).toBe('Удалить поле «query»?')
    expect(dtoRemoveDialog('tag', 2)).toMatchObject({ title: 'Удалить тип «tag»?', requireName: null })
    expect(dtoRemoveDialog('tag', 2).text).toContain('полей: 2')
    expect(dtoRemoveDialog('tag', 0).text).not.toContain('полей')
  })
})
