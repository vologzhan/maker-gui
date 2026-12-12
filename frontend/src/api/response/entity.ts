import type { Time, Uuid } from '../types'

export type EntityCreate = {
  errors: EntityFieldError[]
}

export type EntityUpdate = {
  errors: EntityFieldError[]
}

export type EntityDelete = {
}

export type EntityFieldError = {
  name: string
  message: string
}

