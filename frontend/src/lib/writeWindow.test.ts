import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeAttribute, TreeEntity, TreeGet } from '../api/response/tree'

const mocks = vi.hoisted(() => ({ entUpdate: vi.fn(), attrUpdate: vi.fn(), ctlUpdate: vi.fn(), dtoUpdate: vi.fn(), treeGet: vi.fn() }))
vi.mock('../api/controller/entity', () => ({ entity: { update: mocks.entUpdate } }))
vi.mock('../api/controller/attribute', () => ({ attribute: { update: mocks.attrUpdate } }))
vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.treeGet } }))
vi.mock('../api/controller/controller', () => ({ controller: { update: mocks.ctlUpdate } }))
vi.mock('../api/controller/dto', () => ({ dto: { update: mocks.dtoUpdate } }))

import { Cancelled } from './autosave'
import { renameEntity, renameItem, writeAttribute } from './actions'
import { buildTree, flatten, type TreeNode } from './tree'
import { cancelLinked, confirmLinked, linkedChange } from './linkedChange.svelte'
import { TEXT } from './dictionary'
import { HttpError } from '../api/http'

const table: TreeEntity = { draft: false, errors: [], id: 'post', saved_name: '', name: 'post', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }

const column: TreeAttribute = { ek_column: '', ek_service: '', ek_table: '', ek_type: '', 
  id: 'pk', saved_name: '', saved_type: '', name_db: 'id', default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: true,
  draft: false, type: 'int', length: 0, unique: false, link: false, pk_row: true, errors: [],
}

const link = {
  id: 'c', text: 'comment.post_id', new_name: 'article_id', m2m: false, draft: false, kind: 'column',
  actions: ['unlink', 'rename'], default: 'rename', causes: ['post'], owner: null,
}

function treeWith(entities: TreeEntity[]): TreeGet {
  return {
    templates: [], field_types: [], column_types: [],
    services: [{ clients: [], has_clients: false, 
      draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'svc', name: 'shop', template: 'maker', has_entities: true, has_api: false, requests: [], responses: [], fixed: false,
      entities, controllers: [],
    }],
  }
}

beforeEach(() => {
  mocks.entUpdate.mockReset()
  mocks.attrUpdate.mockReset()
  mocks.treeGet.mockResolvedValue({ templates: [], services: [], field_types: [], column_types: [] })
  if (linkedChange.active) cancelLinked()
})

describe('правка через одну обёртку', () => {
  it('без связей — один запрос с пустыми version и choices, окна нет', async () => {
    mocks.entUpdate.mockResolvedValueOnce({ errors: [], linked: null })
    await expect(renameEntity(table, 'article')).resolves.toEqual({ errors: [] })
    expect(mocks.entUpdate).toHaveBeenCalledTimes(1)
    expect(mocks.entUpdate).toHaveBeenCalledWith(expect.objectContaining({ id: 'post', name: 'article', version: '', choices: [] }))
    expect(linkedChange.active).toBeNull()
  })

  it('со связями — окно; подтверждение шлёт version и выбор', async () => {
    mocks.entUpdate
      .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [link] } })
      .mockResolvedValueOnce({ errors: [], linked: null })
    const done = renameEntity(table, 'article')
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(linkedChange.active?.title).toBe('Rename table "post" to "article"?')
    await confirmLinked()
    expect(mocks.entUpdate).toHaveBeenNthCalledWith(2, expect.objectContaining({ version: 'v1', choices: [{ id: 'c', action: 'rename' }] }))
    await expect(done).resolves.toEqual({ errors: [] })
    expect(linkedChange.active).toBeNull()
  })

  it('Cancel — отмена, запроса с выбором нет, вызывающий получает Cancelled', async () => {
    mocks.entUpdate.mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [link] } })
    const done = renameEntity(table, 'article')
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    cancelLinked()
    await expect(done).rejects.toBeInstanceOf(Cancelled)
    expect(mocks.entUpdate).toHaveBeenCalledTimes(1)
  })

  it('ошибка в ответе на подтверждение — текст в окне, окно остаётся', async () => {
    mocks.entUpdate
      .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [link] } })
      .mockResolvedValueOnce({ errors: [{ name: 'name', message: 'name is taken' }], linked: null })
    const done = renameEntity(table, 'article')
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    await confirmLinked()
    expect(linkedChange.active?.error).toBe('name is taken')
    cancelLinked()
    await expect(done).rejects.toBeInstanceOf(Cancelled)
  })

  it('смена типа PK — окно с предупреждением о потере значений и предупреждением NOT NULL', async () => {
    mocks.attrUpdate
      .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [], pk_name: 'id', pk_type: 'uuid', recreated: 2, not_null: true } })
      .mockResolvedValueOnce({ errors: [], linked: null })
    const done = writeAttribute(table, column, { type: 'uuid' })
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(linkedChange.active?.title).toBe(TEXT.changePkTitle('post'))
    expect(linkedChange.active?.warning).toContain(TEXT.pkRecreated)
    expect(linkedChange.active?.warning).toContain('The migration may fail')
    await confirmLinked()
    await expect(done).resolves.toEqual({ errors: [] })
  })

  it('список изменился — новое предупреждение видно в окне', async () => {
    const linked = { version: 'v1', links: [], pk_name: 'uuid', pk_type: 'uuid', recreated: 0, not_null: false }
    mocks.attrUpdate
      .mockResolvedValueOnce({ errors: [], linked })
      .mockResolvedValueOnce({ errors: [], linked: { ...linked, version: 'v2', recreated: 1 } })
    const done = writeAttribute(table, column, { type: 'uuid' })
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(linkedChange.active?.warning).toBe('')
    await confirmLinked()
    expect(linkedChange.active?.warning).toBe(TEXT.pkRecreated)
    cancelLinked()
    await expect(done).rejects.toBeInstanceOf(Cancelled)
  })

  it('после ошибки записи нет в дереве — остаётся только Cancel; запись есть — можно повторить', async () => {
    for (const exists of [false, true]) {
      mocks.treeGet.mockResolvedValue(treeWith(exists ? [{ ...table, attributes: [column] }] : []))
      mocks.entUpdate
        .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [link] } })
        .mockRejectedValueOnce(new HttpError('conflict', 409))
      mocks.attrUpdate
        .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [link], pk_name: 'id', pk_type: 'uuid', recreated: 0, not_null: false } })
        .mockRejectedValueOnce(new HttpError('conflict', 409))
      for (const write of [() => renameEntity(table, 'article'), () => writeAttribute(table, column, { type: 'uuid' })]) {
        const done = write()
        await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
        await confirmLinked()
        expect(linkedChange.active?.error).toBe('conflict')
        expect(linkedChange.active?.gone).toBe(!exists)
        cancelLinked()
        await expect(done).rejects.toBeInstanceOf(Cancelled)
      }
    }
  })
})

describe('переименование через renameItem: дерево, строка и страница одна функция', () => {
  const apiData: TreeGet = {
    templates: [], field_types: [], column_types: [],
    services: [{ clients: [], has_clients: false, 
      draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'svc', name: 'shop', template: 'maker', has_entities: false, has_api: true, fixed: false,
      entities: [], controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'product', path: '', endpoints: [] }],
      requests: [{ id: 'file', saved_name: '', name: 'product', draft: false, errors: [], dtos: [{ source_id: null, id: 'dto', saved_name: '', name: 'search', fields: [], draft: false, errors: [] }] }],
      responses: [],
    }],
  }
  const nodeOf = (kind: string) => flatten(buildTree(apiData)).find((n) => n.kind === kind) as TreeNode

  beforeEach(() => {
    mocks.ctlUpdate.mockReset()
    mocks.dtoUpdate.mockReset()
  })

  it('отмена переименования контроллера с окном — Cancelled, в дерево имя не попадает', async () => {
    mocks.ctlUpdate.mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [{ id: 'g', text: 'request / product', kind: 'dto', actions: ['rename', 'keep'], default: 'rename', causes: ['ctl'], owner: null, draft: false }] } })
    const done = renameItem(nodeOf('controller'), 'catalog')
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(mocks.ctlUpdate).toHaveBeenCalledTimes(1)
    cancelLinked()
    await expect(done).rejects.toBeInstanceOf(Cancelled)
    expect(mocks.ctlUpdate).toHaveBeenCalledTimes(1)
  })

  it('переименование Dto с одним предупреждением без строк — окно открыто, подтверждение шлёт version', async () => {
    mocks.dtoUpdate
      .mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [], endpoints: [], manual: [{ id: 'dto', kind: 'dto', text: 'request / search', causes: ['dto'] }] } })
      .mockResolvedValueOnce({ errors: [], linked: null })
    const done = renameItem(nodeOf('dto'), 'lookup')
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(linkedChange.active?.notes).toEqual([{ key: 'manual:0', group: 'manual', text: 'request / search', causes: ['dto'] }])
    await confirmLinked()
    expect(mocks.dtoUpdate).toHaveBeenLastCalledWith({ id: 'dto', name: 'lookup', file_id: 'file', version: 'v1', choices: [] })
    await done
  })

  it('без строк и предупреждений переименование проходит без окна', async () => {
    mocks.ctlUpdate.mockResolvedValueOnce({ errors: [], linked: { version: 'v1', links: [], endpoints: [], manual: [] } })
    await renameItem(nodeOf('controller'), 'catalog')
    expect(linkedChange.active).toBeNull()
    expect(mocks.ctlUpdate).toHaveBeenCalledTimes(1)
  })
})
