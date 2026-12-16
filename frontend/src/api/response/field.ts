import type * as types from '../types'
import type * as response from '.'

export type FieldCreate = {
  errors: response.FieldError[]
}

export type FieldUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type FieldDelete = {
  linked: response.LinkList | null
}

