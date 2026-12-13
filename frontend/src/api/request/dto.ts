import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type DtoCreate = {
  file_id: types.Uuid
  id: types.Uuid
  name: string
  draft: boolean
}

export const DtoCreate: Sources<DtoCreate> = {
  file_id: 'path',
  id: 'body',
  name: 'body',
  draft: 'body',
}

export type DtoUpdate = {
  id: types.Uuid
  name: string
  file_id: types.Uuid
  version: string
  choices: request.LinkChoice[]
}

export const DtoUpdate: Sources<DtoUpdate> = {
  id: 'path',
  name: 'body',
  file_id: 'body',
  version: 'body',
  choices: 'body',
}

export type DtoDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const DtoDelete: Sources<DtoDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

export type DtoCreateForEndpoint = {
  endpoint_id: types.Uuid
  id: types.Uuid
  section: string
  name: string
  file_id: types.Uuid
  file_name: string
}

export const DtoCreateForEndpoint: Sources<DtoCreateForEndpoint> = {
  endpoint_id: 'path',
  id: 'body',
  section: 'body',
  name: 'body',
  file_id: 'body',
  file_name: 'body',
}

export type DtoName = {
  endpoint_id: types.Uuid
  section: string
}

export const DtoName: Sources<DtoName> = {
  endpoint_id: 'body',
  section: 'body',
}

