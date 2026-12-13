import { describe, expect, it } from 'vitest'
import { fkNameFollows } from './panel/columnRows'
import { refName } from './fieldType'
import { dtoNamesOfController } from './panel/fieldRows'
import { linkTableOptions } from './createDialog'
import type { TreeController } from '../api/response/tree'
import type { TreeNode } from './tree'

describe('имя FK-колонки при выборе таблицы (FAQ 10, Р7)', () => {
  it('пустое имя или равное выведенному от прошлой таблицы — запрашивается у API', () => {
    expect(fkNameFollows('', '', 'id')).toBe(true)
    expect(fkNameFollows('user_id', 'user', 'id')).toBe(true)
  })

  it('имя, введённое вручную, не трогается', () => {
    expect(fkNameFollows('owner', 'user', 'id')).toBe(false)
    expect(fkNameFollows('user_id', '', 'id')).toBe(false)
  })
})

describe('списки целей с черновиками (№15)', () => {
  it('безымянный черновик — uuid, названный — имя', () => {
    expect(refName('', 'uuid-1')).toBe('uuid-1')
    expect(refName('tag', 'uuid-2')).toBe('tag')
  })

  it('типы DTO контроллера включают черновики', () => {
    const controller = { dtos: [{ id: 'd1', saved_name: '', name: 'tag', draft: false, errors: [], fields: [] }, { id: 'd2', saved_name: '', name: '', draft: true, errors: [], fields: [] }] } as unknown as TreeController
    expect(dtoNamesOfController(controller)).toEqual(['tag', 'd2'])
  })

  it('таблицы m2m включают черновики', () => {
    const named = { key: 'entity:post', kind: 'entity', id: 'post', name: 'post', draft: false, children: [] } as unknown as TreeNode
    const draft = { key: 'entity:d', kind: 'entity', id: 'd', name: '', draft: true, children: [] } as unknown as TreeNode
    const anchor = { key: 'entities', kind: 'entities', id: 'svc', name: 'Tables', children: [named, draft] } as unknown as TreeNode
    expect(linkTableOptions(anchor)).toEqual(['post', 'd'])
  })
})
