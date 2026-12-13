import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type ControllerCreate = {
  service_id: types.Uuid
  id: types.Uuid
  name: string
  path: string
  draft: boolean
}

export const ControllerCreate: Sources<ControllerCreate> = {
  service_id: 'path',
  id: 'body',
  name: 'body',
  path: 'body',
  draft: 'body',
}

export type ControllerUpdate = {
  id: types.Uuid
  name: string
  path: string
  version: string
  choices: request.LinkChoice[]
}

export const ControllerUpdate: Sources<ControllerUpdate> = {
  id: 'path',
  name: 'body',
  path: 'body',
  version: 'body',
  choices: 'body',
}

export type ControllerDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const ControllerDelete: Sources<ControllerDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

