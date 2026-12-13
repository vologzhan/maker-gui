import type * as types from '../types'
import type * as response from '.'

export type EntityCreate = {
  errors: response.FieldError[]
}

export type EntityUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type EntityDelete = {
  linked: response.LinkList | null
}

