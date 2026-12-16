import type * as types from '../types'
import type * as response from '.'

export type ClientCreate = {
  errors: response.FieldError[]
}

export type ClientUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type ClientSelection = {
  errors: response.FieldError[]
}

export type ClientRefresh = {
  errors: response.FieldError[]
}

