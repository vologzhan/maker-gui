import type { Time, Uuid } from '../types'

export type EndpointCreate = {
  errors: EndpointFieldError[]
}

export type EndpointUpdate = {
  errors: EndpointFieldError[]
}

export type EndpointDelete = {
}

export type EndpointFieldError = {
  name: string
  message: string
}

