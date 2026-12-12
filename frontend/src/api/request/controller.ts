import type { Time, Uuid } from '../types'

export type ControllerCreate = {
  service_id: Uuid
  id: Uuid
  name: string
  path: string
  draft: boolean
}

export type ControllerUpdate = {
  id: Uuid
  name: string
  path: string
}

export type ControllerDelete = {
  id: Uuid
}

export type ControllerFieldError = {
  name: string
  message: string
}

