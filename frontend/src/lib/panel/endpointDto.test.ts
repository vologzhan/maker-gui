import { describe, expect, it } from 'vitest'
import type { TreeClient, TreeEndpoint, TreeGet, TreeService } from '../../api/response/tree'
import { sectionCreates } from '../actions'
import { initialValues } from '../createDialog'
import { buildTree, flatten, type TreeNode } from '../tree'
import { endpointDtoRequest } from './endpointDto'

const method: TreeEndpoint = { id: 'mm', name: 'Create', saved_name: 'Create', method: 'POST', path: '/breeds', full_path: '/breeds', draft: false, request_id: null, response_id: null, errors: [], source_id: null, timeout_ms: null, retries: null }
const manual: TreeClient = { id: 'mc', name: 'breed', saved_name: 'breed', source: '', source_id: null, url: '', timeout_ms: 10000, retries: 0,
  endpoints: [method], requests: [{ id: 'mq', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [] }],
  responses: [{ id: 'mr', name: 'breed', saved_name: 'breed', draft: false, errors: [], dtos: [] }], stale: [], draft: false, errors: [] }
const service: TreeService = { clients: [manual], has_clients: true, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'svc', name: 'shop', template: 'go', has_entities: false, has_api: true, fixed: false, entities: [],
  controllers: [{ id: 'ctl', name: 'item', saved_name: 'item', path: '', draft: false, errors: [], endpoints: [{ ...method, id: 'se', request_id: null }] }],
  requests: [{ id: 'sq', name: 'item', saved_name: 'item', draft: false, errors: [], dtos: [] }], responses: [] }
const data: TreeGet = { templates: [], field_types: [], column_types: [], services: [service] }

function nodeOf(id: string): TreeNode {
  const hit = flatten(buildTree(data)).find((n) => n.id === id)
  if (!hit) throw new Error(`нет ${id}`)
  return hit
}

describe('Dto метода клиента (№31)', () => {
  it('файл клиента фиксирован: выбора файла нет, Dto пишется в него', () => {
    const request = endpointDtoRequest(nodeOf('mm'), 'request')
    expect(request).toMatchObject({ files: [{ id: 'mq', name: 'breed' }], fixedFile: 'mq' })
    expect(initialValues(request, []).file).toBe('mq')
  })

  it('метод сервиса выбирает файл как раньше', () => {
    expect(endpointDtoRequest(nodeOf('se'), 'request').fixedFile).toBeNull()
  })

  it('раздел Requests клиента создаёт Dto с id файла клиента', () => {
    const section = nodeOf('mq')
    expect(section.kind).toBe('dtoSection')
    expect(sectionCreates(section)).toEqual([expect.objectContaining({ op: 'create', request: { kind: 'dto', anchor: section } })])
  })
})
