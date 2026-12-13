import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type DtoFileCreate = {
  service_id: types.Uuid
  id: types.Uuid
  section: string
  name: string
  draft: boolean
}

export const DtoFileCreate: Sources<DtoFileCreate> = {
  service_id: 'path',
  id: 'body',
  section: 'body',
  name: 'body',
  draft: 'body',
}

export type DtoFileUpdate = {
  id: types.Uuid
  name: string
  version: string
  choices: request.LinkChoice[]
}

export const DtoFileUpdate: Sources<DtoFileUpdate> = {
  id: 'path',
  name: 'body',
  version: 'body',
  choices: 'body',
}

export type DtoFileDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const DtoFileDelete: Sources<DtoFileDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

