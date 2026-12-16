import type * as types from '../types'
import type * as response from '.'

export type EndpointCreate = {
  errors: response.FieldError[]
}

export type EndpointUpdate = {
  errors: response.FieldError[]
  linked: response.LinkList | null
}

export type EndpointDelete = {
  linked: response.LinkList | null
}

