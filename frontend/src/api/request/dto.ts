import type { Time, Uuid } from '../types'

export type DtoCreate = {
  controller_id: Uuid
  id: Uuid
  name: string
}

export type DtoUpdate = {
  id: Uuid
  name: string
}

export type DtoDelete = {
  id: Uuid
}

