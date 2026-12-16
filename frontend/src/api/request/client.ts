import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type ClientCreate = {
  service_id: types.Uuid
  id: types.Uuid
  name: string
  source_id?: types.Uuid
  url: string
  draft: boolean
}

export const ClientCreate: Sources<ClientCreate> = {
  service_id: 'path',
  id: 'body',
  name: 'body',
  source_id: 'body',
  url: 'body',
  draft: 'body',
}

export type ClientItem = {
  id: types.Uuid
  selected: boolean
}

export const ClientItem: Sources<ClientItem> = {
  id: 'body',
  selected: 'body',
}

export type ClientUpdate = {
  id: types.Uuid
  name: string
  url: string
  timeout_ms: number
  retries: number
  version: string
  choices: request.LinkChoice[]
}

export const ClientUpdate: Sources<ClientUpdate> = {
  id: 'path',
  name: 'body',
  url: 'body',
  timeout_ms: 'body',
  retries: 'body',
  version: 'body',
  choices: 'body',
}

export type ClientSelection = {
  id: types.Uuid
  items: request.ClientItem[]
}

export const ClientSelection: Sources<ClientSelection> = {
  id: 'path',
  items: 'body',
}

export type ClientRefresh = {
  id: types.Uuid
}

export const ClientRefresh: Sources<ClientRefresh> = {
  id: 'path',
}

export type ClientDelete = {
  id: types.Uuid
}

export const ClientDelete: Sources<ClientDelete> = {
  id: 'path',
}

