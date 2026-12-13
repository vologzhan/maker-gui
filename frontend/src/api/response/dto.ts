import type * as types from '../types'
import type * as response from '.'

export type DtoCreate = {
  errors: response.FieldError[]
}

export type DtoUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type DtoDelete = {
  linked: response.LinkList | null
}

export type DtoName = {
  name: string
}

