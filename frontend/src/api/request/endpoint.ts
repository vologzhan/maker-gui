import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type EndpointCreate = {
  controller_id: types.Uuid
  id: types.Uuid
  name: string
  method: string
  path: string
  draft: boolean
  request_id?: types.Uuid
  response_id?: types.Uuid
  timeout_ms?: number
  retries?: number
}

export const EndpointCreate: Sources<EndpointCreate> = {
  controller_id: 'path',
  id: 'body',
  name: 'body',
  method: 'body',
  path: 'body',
  draft: 'body',
  request_id: 'body',
  response_id: 'body',
  timeout_ms: 'body',
  retries: 'body',
}

export type EndpointUpdate = {
  id: types.Uuid
  name: string
  method: string
  path: string
  request_id?: types.Uuid
  response_id?: types.Uuid
  version: string
  choices: request.LinkChoice[]
  timeout_ms?: number
  retries?: number
}

export const EndpointUpdate: Sources<EndpointUpdate> = {
  id: 'path',
  name: 'body',
  method: 'body',
  path: 'body',
  request_id: 'body',
  response_id: 'body',
  version: 'body',
  choices: 'body',
  timeout_ms: 'body',
  retries: 'body',
}

export type EndpointDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const EndpointDelete: Sources<EndpointDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

