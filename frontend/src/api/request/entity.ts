import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type EntityCreate = {
  service_id: types.Uuid
  id: types.Uuid
  name: string
  link_tables: string[]
  draft: boolean
}

export const EntityCreate: Sources<EntityCreate> = {
  service_id: 'path',
  id: 'body',
  name: 'body',
  link_tables: 'body',
  draft: 'body',
}

export type EntityUpdate = {
  id: types.Uuid
  name: string
  m2m: boolean
  link_columns: types.Uuid[]
  link_tables: string[]
  version: string
  choices: request.LinkChoice[]
}

export const EntityUpdate: Sources<EntityUpdate> = {
  id: 'path',
  name: 'body',
  m2m: 'body',
  link_columns: 'body',
  link_tables: 'body',
  version: 'body',
  choices: 'body',
}

export type EntityDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const EntityDelete: Sources<EntityDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

