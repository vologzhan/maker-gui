import type { Time, Uuid } from '../types'

export type EntityCreate = {
  service_id: Uuid
  id: Uuid
  name: string
}

export type EntityUpdate = {
  id: Uuid
  name: string
}

export type EntityDelete = {
  id: Uuid
}

