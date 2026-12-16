import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type FieldCreate = {
  parent_id: types.Uuid
  id: types.Uuid
  dto_id?: types.Uuid
  name: string
  type: string
  array: boolean
  optional: boolean
  header: string
  draft: boolean
  from_path: boolean
  from_header: boolean
  from_body: boolean
  from_query: boolean
}

export const FieldCreate: Sources<FieldCreate> = {
  parent_id: 'path',
  id: 'body',
  dto_id: 'body',
  name: 'body',
  type: 'body',
  array: 'body',
  optional: 'body',
  header: 'body',
  draft: 'body',
  from_path: 'body',
  from_header: 'body',
  from_body: 'body',
  from_query: 'body',
}

export type FieldUpdate = {
  id: types.Uuid
  name: string
  type: string
  array: boolean
  optional: boolean
  header: string
  from_path: boolean
  from_header: boolean
  from_body: boolean
  from_query: boolean
  dto_id?: types.Uuid
  version: string
  choices: request.LinkChoice[]
}

export const FieldUpdate: Sources<FieldUpdate> = {
  id: 'path',
  name: 'body',
  type: 'body',
  array: 'body',
  optional: 'body',
  header: 'body',
  from_path: 'body',
  from_header: 'body',
  from_body: 'body',
  from_query: 'body',
  dto_id: 'body',
  version: 'body',
  choices: 'body',
}

export type FieldDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const FieldDelete: Sources<FieldDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

