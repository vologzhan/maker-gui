import type { Time, Uuid } from '../types'

export type ServiceCreate = {
}

export type ServiceUpdate = {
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

// dto
export type ServiceContainer = {
  name: string
  status: string
  ports: string
}

