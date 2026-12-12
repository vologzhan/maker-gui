import type { Time, Uuid } from '../types'

export type EndpointCreate = {
  controller_id: Uuid
  id: Uuid
  name: string
  method: string
  path: string
  draft: boolean
}

export type EndpointUpdate = {
  id: Uuid
  name: string
  method: string
  path: string
}

export type EndpointDelete = {
  id: Uuid
}

export type EndpointFieldError = {
  name: string
  message: string
}

