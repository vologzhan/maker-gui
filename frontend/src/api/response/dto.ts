import type { Time, Uuid } from '../types'

export type DtoCreate = {
  errors: DtoFieldError[]
}

export type DtoUpdate = {
  errors: DtoFieldError[]
}

export type DtoDelete = {
}

export type DtoFieldError = {
  name: string
  message: string
}

