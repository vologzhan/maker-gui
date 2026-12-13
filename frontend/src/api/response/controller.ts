import type * as types from '../types'
import type * as response from '.'

export type ControllerCreate = {
  errors: response.FieldError[]
}

export type ControllerUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type ControllerDelete = {
  linked: response.LinkList | null
}

