import { describe, expect, it } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'
import { columnRemoveDialog, dtoRemoveDialog, fieldRemoveDialog, removeDialog } from './removeDialog'
import { buildTree, flatten, type TreeNode } from './tree'

const svc: TreeService = { draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'svc', name: 'maker-gui', template: 'maker', has_entities: true, has_controllers: true,
  has_fields: true, fixed: false,
  entities: [{ draft: false, errors: [], id: 'ent', name: 'user', attributes: [], m2m: false, relations: [] }],
  controllers: [{ draft: false, errors: [], id: 'ctl', name: 'item', path: '/api/item', dtos: [],
    endpoints: [{ id: 'ep', name: 'list', method: 'GET', path: '', full_path: '/api/item', draft: false, errors: [], request: [], response: [] }],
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
    expect(dlg.title).toContain('Delete service')
    expect(dlg.text).toContain('3')
  })

  it('сервис с незаписанным именем: подтверждение по имени на диске', () => {
    for (const name of ['', 'Bad name']) {
      const tree = buildTree({ ...data, services: [{ ...svc, name, saved_name: 'maker-gui', draft: true }] })
      const dlg = removeDialog(tree[0].children[0], 0)
      expect(dlg.requireName).toBe('maker-gui')
      expect(dlg.title).toBe('Delete service "maker-gui"?')
    }
  })

  it('незаписанный сервис без имени: ввод имени не нужен', () => {
    const tree = buildTree({ ...data, services: [{ ...svc, name: '', draft: true }] })
    expect(removeDialog(tree[0].children[0], 0).requireName).toBeNull()
  })

  it('контроллер: подписи и текст (FAQ 14)', () => {
    const dlg = removeDialog(nodeOf('controller'), 1)
    expect(dlg.title).toContain('Delete controller')
    expect(dlg.text).toContain('The controller and its endpoints will be deleted.')
    expect(dlg.requireName).toBeNull()
  })

  it('endpoint и таблица: свой заголовок, без ввода имени', () => {
    expect(removeDialog(nodeOf('endpoint'), 0).title).toContain('Delete endpoint')
    expect(removeDialog(nodeOf('entity'), 0).title).toContain('Delete table')
    expect(removeDialog(nodeOf('entity'), 0).requireName).toBeNull()
  })

  it('колонка, поле и тип DTO: заголовок с именем, у типа — счётчик полей (FAQ 7)', () => {
    expect(columnRemoveDialog('title').title).toBe('Delete column "title"?')
    expect(fieldRemoveDialog('query').title).toBe('Delete field "query"?')
    expect(dtoRemoveDialog('tag', 2)).toMatchObject({ title: 'Delete dto type "tag"?', requireName: null })
    expect(dtoRemoveDialog('tag', 2).text).toBe('Its fields will be deleted too: 2.')
    expect(dtoRemoveDialog('tag', 0).text).toBe('The dto type will be deleted.')
  })
})
