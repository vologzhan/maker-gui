import { describe, expect, it } from 'vitest'
import type { TreeGet, TreeService } from '../api/response/tree'
import { buildTree, flatten, type TreeNode } from './tree'
import { dtoNamesOf, fieldLocks, partOf, SCALAR_TYPES, sourceOptions, typeOptions } from './fieldType'

function dtoService(): TreeService {
  const dtoOf = (id: string, name: string) => ({
    id, name, fields: [{ id: `${id}-f`, name: 'value', type: 'string', array: false, optional: false, source: '', draft: false, missing: [], error: '' }],
  })
  const ctl = (id: string, name: string, dto: string) => ({
    id, name, path: `/api/${name}`, endpoints: [{
      id: `${id}-ep`, name: 'run', method: 'Get', path: '/run', full_path: '', draft: false, missing: [],
      request: [{ id: `${id}-rq`, name: 'body', type: 'string', array: false, optional: false, source: 'body', draft: false, missing: [], error: '' }],
      response: [],
    }], dtos: [dtoOf(`${id}-dto`, dto)],
  })
  return {
    id: 'svc', name: 'maker-gui', template: 'maker', has_entities: false, has_controllers: true,
    has_fields: true, route_paths: true, shared_types: true, fixed: true, entities: [],
    controllers: [ctl('a', 'alpha', 'AlphaDto'), ctl('b', 'beta', 'BetaDto')],
  }
}

function find(roots: TreeNode[], name: string, under?: string): TreeNode {
  const hit = flatten(roots).find((n) => n.name === name && (under === undefined || n.path.includes(under)))
  if (!hit) throw new Error(`нет узла ${name}`)
  return hit
}

describe('typeOptions', () => {
  it('содержит скаляры и DTO-типы только своего контроллера', () => {
    const data: TreeGet = { templates: [], services: [dtoService()] }
    const roots = buildTree(data)
    const field = find(roots, 'body', 'alpha')
    const options = typeOptions(dtoNamesOf(field))
    expect(options).toEqual(['', ...SCALAR_TYPES, 'AlphaDto'])
    expect(options).not.toContain('BetaDto')
  })
})

describe('fieldLocks', () => {
  it('у path-поля имя и источник заблокированы', () => {
    expect(fieldLocks('request', 'path')).toMatchObject({ name: true, source: true, hasSource: true })
  })

  it('у response-поля источника нет', () => {
    expect(fieldLocks('response', '')).toMatchObject({ hasSource: false, name: false })
  })

  it('у поля запроса query и body имя и источник редактируются', () => {
    expect(fieldLocks('request', 'query')).toMatchObject({ name: false, source: false, hasSource: true })
  })
})

describe('partOf', () => {
  it('часть поля — по разделу или по DTO-типу', () => {
    const roots = buildTree({ templates: [], services: [dtoService()] })
    expect(partOf(find(roots, 'body', 'alpha'))).toBe('request')
    expect(partOf(find(roots, 'value', 'alpha'))).toBe('dto')
  })
})

describe('sourceOptions', () => {
  it('у обычного поля нет path: path-поля создаются только из пути endpoint (FAQ 36)', () => {
    expect(sourceOptions(false)).toEqual(['', 'query', 'body'])
  })

  it('у path-поля единственный вариант — path', () => {
    expect(sourceOptions(true)).toEqual(['path'])
  })
})
