import type * as types from '../types'
import type * as response from '.'

export type ServiceCreate = {
  errors: response.FieldError[]
}

export type ServiceUpdate = {
  errors: response.FieldError[]
}

export type ServiceContainers = {
  has_compose: boolean
  containers: response.ServiceContainer[]
}

export type ServiceContainer = {
  name: string
  status: string
  ports: string
}

