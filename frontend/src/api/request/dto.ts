import type { Time, Uuid } from '../types'

export type DtoCreate = {
  controller_id: Uuid
  id: Uuid
  name: string
  draft: boolean
}

export type DtoUpdate = {
  id: Uuid
  name: string
}

export type DtoDelete = {
  id: Uuid
}

export type DtoFieldError = {
  name: string
  message: string
}

