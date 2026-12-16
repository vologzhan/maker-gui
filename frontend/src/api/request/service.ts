import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type ServiceCreate = {
  id: types.Uuid
  name: string
  template: string
  draft: boolean
}

export const ServiceCreate: Sources<ServiceCreate> = {
  id: 'body',
  name: 'body',
  template: 'body',
  draft: 'body',
}

export type ServiceUpdate = {
  id: types.Uuid
  name: string
  template: string
  version: string
  choices: request.LinkChoice[]
}

export const ServiceUpdate: Sources<ServiceUpdate> = {
  id: 'path',
  name: 'body',
  template: 'body',
  version: 'body',
  choices: 'body',
}

export type ServiceDelete = {
  id: types.Uuid
  preview: boolean
  version: string
  choices: request.LinkChoice[]
}

export const ServiceDelete: Sources<ServiceDelete> = {
  id: 'path',
  preview: 'body',
  version: 'body',
  choices: 'body',
}

export type ServiceMigrate = {
  id: types.Uuid
}

export const ServiceMigrate: Sources<ServiceMigrate> = {
  id: 'path',
}

export type ServiceContainers = {
  id: types.Uuid
}

export const ServiceContainers: Sources<ServiceContainers> = {
  id: 'path',
}

export type ServiceComposeUp = {
  id: types.Uuid
}

export const ServiceComposeUp: Sources<ServiceComposeUp> = {
  id: 'path',
}

export type ServiceComposeDown = {
  id: types.Uuid
}

export const ServiceComposeDown: Sources<ServiceComposeDown> = {
  id: 'path',
}

