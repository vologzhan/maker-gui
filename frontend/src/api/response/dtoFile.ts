import type * as types from '../types'
import type * as response from '.'

export type DtoFileCreate = {
  errors: response.FieldError[]
}

export type DtoFileUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type DtoFileDelete = {
  linked: response.LinkList | null
}

