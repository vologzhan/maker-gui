import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TreeAttribute, TreeField, TreeGet, TreeService } from '../api/response/tree'

const mocks = vi.hoisted(() => ({ entDelete: vi.fn(), dtoDelete: vi.fn(), ctlDelete: vi.fn(), treeGet: vi.fn() }))
vi.mock('../api/controller/entity', () => ({ entity: { delete: mocks.entDelete } }))
vi.mock('../api/controller/dto', () => ({ dto: { delete: mocks.dtoDelete } }))
vi.mock('../api/controller/tree', () => ({ tree: { get: mocks.treeGet } }))
vi.mock('../api/controller/controller', () => ({ controller: { delete: mocks.ctlDelete } }))

import { HttpError } from '../api/http'
import { removeDto, removeNode, removePlain } from './actions'
import { cancelLinked, confirmLinked, linkedChange, setLinkChoices } from './linkedChange.svelte'
import { shownRows } from './linkedRows'
import { buildTree, flatten, type TreeNode } from './tree'
import { toasts } from './toasts.svelte'

const data: TreeGet = {
  templates: [], field_types: [], column_types: [],
  services: [{ clients: [], has_clients: false, 
    draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'shop', template: 'maker', has_entities: true, has_api: false, requests: [], responses: [], fixed: false,
    entities: [{ draft: false, errors: [], id: 'post', saved_name: '', name: 'post', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }],
    controllers: [],
  }],
}

function table(): TreeNode {
  return flatten(buildTree(data)).find((n) => n.kind === 'entity') as TreeNode
}

const link = {
  id: 'c', text: 'comment.post_id', new_name: '', m2m: false, draft: false, kind: 'column',
  actions: ['unlink', 'delete'], default: 'unlink', causes: ['post'], owner: null,
}

beforeEach(() => {
  mocks.entDelete.mockReset()
  mocks.treeGet.mockReset()
  mocks.treeGet.mockResolvedValue(data)
  if (linkedChange.active) cancelLinked()
})

describe('удаление таблицы через одно окно', () => {
  it('предпросмотр со связями открывает окно со списком; подтверждение шлёт DELETE с выбором', async () => {
    mocks.entDelete
      .mockResolvedValueOnce({ linked: { version: 'v1', links: [link] } })
      .mockResolvedValueOnce({ linked: null })
    const done = removeNode(table())
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(mocks.entDelete).toHaveBeenNthCalledWith(1, { id: 'post', preview: true, version: '', choices: [] })
    expect(linkedChange.active?.links.map((l) => l.id)).toEqual(['c'])
    await confirmLinked()
    expect(mocks.entDelete).toHaveBeenNthCalledWith(2, { id: 'post', preview: false, version: 'v1', choices: [{ id: 'c', action: 'unlink' }] })
    await done
    expect(linkedChange.active).toBeNull()
    expect(mocks.treeGet).toHaveBeenCalled()
  })

  it('без связей окно без списка; Cancel не шлёт DELETE', async () => {
    mocks.entDelete.mockResolvedValueOnce({ linked: null })
    const done = removeNode(table())
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(linkedChange.active?.links).toEqual([])
    cancelLinked()
    await done
    expect(mocks.entDelete).toHaveBeenCalledTimes(1)
  })

  it('после ошибки таблицы нет в дереве — остаётся только Cancel', async () => {
    mocks.entDelete
      .mockResolvedValueOnce({ linked: { version: 'v1', links: [link] } })
      .mockRejectedValueOnce(new HttpError('conflict', 409))
    const done = removeNode(table())
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    mocks.treeGet.mockResolvedValue({ ...data, services: [{ ...data.services[0], entities: [] }] })
    await confirmLinked()
    expect(linkedChange.active).toMatchObject({ error: 'conflict', gone: true })
    cancelLinked()
    await done
  })

  it('DTO, колонка, поле: после ошибки записи нет — только Cancel, запись есть — можно повторить', async () => {
    const column: TreeAttribute = { ek_column: '', ek_service: '', ek_table: '', ek_type: '', 
      id: 'col', saved_name: '', saved_type: '', name_db: 'title', default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
      draft: false, type: 'int', length: 0, unique: false, link: false, pk_row: false, errors: [],
    }
    const field = (id: string): TreeField => ({ source_id: null, id, saved_name: '', name: id, type: 'string', array: false, optional: false, header: '', from_path: false, from_header: false, from_body: false, from_query: false, dto_id: null, draft: false, errors: [] })
    const own = { draft: false, errors: [] }
    const full: TreeService = {
      ...data.services[0], has_api: true, responses: [],
      entities: [{ ...data.services[0].entities[0], attributes: [column] }],
      controllers: [{
        ...own, id: 'ctl', saved_name: '', name: 'item', path: '/item',
        endpoints: [{ retries: null, source_id: null, timeout_ms: null, ...own, id: 'ep', saved_name: '', name: 'get', method: 'GET', path: '/', full_path: '/item', request_id: 'dto', response_id: null }],
      }],
      requests: [{ ...own, id: 'file', saved_name: '', name: 'item', dtos: [{ source_id: null, ...own, id: 'dto', saved_name: '', name: 'tag', fields: [field('dtoField')] }] }],
    }
    const dialog = { title: 't', text: 'x', parts: [] }
    const fail = () => Promise.reject(new HttpError('conflict', 409))
    const removes: (() => Promise<void>)[] = [
      () => removeDto('dto', dialog),
      ...['col', 'dtoField'].map((id) => () => removePlain(id, dialog, fail)),
    ]
    for (const services of [[full], data.services]) {
      mocks.treeGet.mockResolvedValue({ ...data, services })
      for (const remove of removes) {
        mocks.dtoDelete.mockReset()
        mocks.dtoDelete.mockResolvedValueOnce({ linked: null }).mockImplementationOnce(fail)
        const done = remove()
        await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
        await confirmLinked()
        expect(linkedChange.active).toMatchObject({ error: 'conflict', gone: services[0] !== full })
        cancelLinked()
        await done
      }
    }
  })

  it('ошибка предпросмотра — тост, окна нет', async () => {
    mocks.entDelete.mockRejectedValueOnce(new Error('preview failed'))
    await removeNode(table())
    expect(linkedChange.active).toBeNull()
    expect(toasts.at(-1)?.text).toBe('preview failed')
  })
})

describe('удаление контроллера: две группы и выбор Keep', () => {
  const ctlData: TreeGet = {
    templates: [], field_types: [], column_types: [],
    services: [{ clients: [], has_clients: false, 
      draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
      id: 'svc', name: 'shop', template: 'maker', has_entities: false, has_api: true, fixed: false,
      entities: [], requests: [], responses: [],
      controllers: [{ draft: false, errors: [], id: 'ctl', saved_name: '', name: 'product', path: '', endpoints: [] }],
    }],
  }
  const controllerNode = () => flatten(buildTree(ctlData)).find((n) => n.kind === 'controller') as TreeNode
  const group = (id: string, text: string, actions: string[], causes: string[]) => ({
    id, text, kind: 'dto', actions, default: 'delete', causes, owner: null, draft: false,
  })
  const g1 = group('g1', 'request / product', ['delete', 'keep'], ['ctl'])
  const g2 = group('g2', 'response / product', ['delete', 'keep'], ['ctl'])
  const field = { id: 'f2', text: 'response / product.items', kind: 'field', actions: ['unlink', 'delete'], default: 'unlink', causes: ['g2'], owner: null, draft: false }

  it('две группы показаны; Keep для второй уходит в запросе, строка поля, зависящая от неё, не уходит', async () => {
    mocks.ctlDelete
      .mockResolvedValueOnce({ linked: { version: 'v1', links: [g1, g2, field], endpoints: [], manual: [] } })
      .mockResolvedValueOnce({ linked: null })
    const done = removeNode(controllerNode())
    await vi.waitFor(() => expect(linkedChange.active).not.toBeNull())
    expect(shownRows(linkedChange.active?.links ?? [], linkedChange.active?.choices ?? {}).map((s) => s.row.id)).toEqual(['g1', 'g2', 'f2'])
    setLinkChoices({ g2: 'keep' })
    await confirmLinked()
    expect(mocks.ctlDelete).toHaveBeenLastCalledWith({
      id: 'ctl', preview: false, version: 'v1', choices: [{ id: 'g1', action: 'delete' }, { id: 'g2', action: 'keep' }],
    })
    await done
  })
})
