import type { Time, Uuid } from '../types'

export type ControllerCreate = {
  service_id: Uuid
  id: Uuid
  name: string
  path: string
}

export type ControllerUpdate = {
  id: Uuid
  name: string
  path: string
}

export type ControllerDelete = {
  id: Uuid
}

