import type { Time, Uuid } from '../types'

export type ServiceCreate = {
  errors: ServiceFieldError[]
}

export type ServiceUpdate = {
  errors: ServiceFieldError[]
}

export type ServiceDelete = {
}

export type ServiceReload = {
}

export type ServiceMigrate = {
}

export type ServiceContainers = {
  has_compose: boolean
  containers: ServiceContainer[]
}

export type ServiceComposeUp = {
}

export type ServiceComposeDown = {
}

export type ServiceContainer = {
  name: string
  status: string
  ports: string
}

export type ServiceFieldError = {
  name: string
  message: string
}

