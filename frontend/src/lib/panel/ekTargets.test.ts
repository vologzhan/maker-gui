import { describe, expect, it } from 'vitest'
import type { TreeService } from '../../api/response/tree'
import type { TreeNode } from '../tree'
import { ekGroups, ekSources, ekValue, parseEkValue } from './ekTargets'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], extra: Partial<TreeNode> = {}): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, saved_name: '', name, path: [], section: null, menu: 'item', draft: false, errors: [], parent: null, children, data: null, ...extra } as TreeNode
}

function service(name: string, tables: string[], extra: Partial<TreeNode> = {}, fixed = false): TreeNode {
  const data = { name, saved_name: name, fixed } as TreeService
  return node('service', name, [node('entities', name, tables.map((t) => node('entity', t, [], { data: { saved_name: t, name: t } as never, parent: null })))], { data: data as never, ...extra })
}

const roots = (services: TreeNode[]): TreeNode[] => [node('services', 'root', services)]

describe('ekSources: список EK table', () => {
  it('таблицы других сервисов одним списком по сервису; свой сервис, набор maker и черновики не входят', () => {
    const order = service('order-service', ['order'])
    const user = service('user-service', ['user', 'profile'])
    const draftService = service('new-service', ['x'], { draft: true })
    const maker = service('maker-gui', ['maker'], {}, true)
    const sources = ekSources(roots([order, user, draftService, maker]), order)
    expect(sources).toEqual([{ service: 'user-service', tables: ['user', 'profile'] }])
  })

  it('черновик таблицы и сервис без таблиц в список не попадают', () => {
    const order = service('order-service', [])
    const user = service('user-service', ['user'])
    const draftTable = node('entity', 'tmp', [], { draft: true, data: { saved_name: '', name: 'tmp' } as never })
    user.children[0].children.push(draftTable)
    const empty = service('empty-service', [])
    expect(ekSources(roots([order, user, empty]), order)).toEqual([{ service: 'user-service', tables: ['user'] }])
  })
})

describe('ekGroups', () => {
  const sources = [{ service: 'user-service', tables: ['user', 'profile'] }]

  it('каждый сервис — группа, значение — сервис и таблица', () => {
    expect(ekGroups(sources, '')).toEqual([
      { key: 'user-service', label: 'user-service', options: [{ value: 'user-service|user', label: 'user' }, { value: 'user-service|profile', label: 'profile' }] },
    ])
  })

  it('текущее значение, которого уже нет в списке, остаётся в своей группе', () => {
    const groups = ekGroups(sources, 'user-service|gone')
    expect(groups[0].options.map((o) => o.label)).toEqual(['user', 'profile', 'gone'])
  })

  it('значение из неизвестного сервиса получает отдельную группу', () => {
    const groups = ekGroups(sources, 'billing|invoice')
    expect(groups.at(-1)).toEqual({ key: 'billing', label: 'billing', options: [{ value: 'billing|invoice', label: 'invoice' }] })
  })
})

describe('ekValue / parseEkValue', () => {
  it('значение — сервис и таблица через |, разбирается обратно', () => {
    expect(ekValue('user-service', 'user')).toBe('user-service|user')
    expect(parseEkValue('user-service|user')).toEqual({ service: 'user-service', table: 'user' })
    expect(parseEkValue('')).toEqual({ service: '', table: '' })
  })
})
