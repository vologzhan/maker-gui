import type { Time, Uuid } from '../types'

export type ControllerCreate = {
  errors: ControllerFieldError[]
}

export type ControllerUpdate = {
  errors: ControllerFieldError[]
}

export type ControllerDelete = {
}

export type ControllerFieldError = {
  name: string
  message: string
}

