import type { Time, Uuid } from '../types'

export type ServiceCreate = {
  id: Uuid
  name: string
  template: string
}

export type ServiceUpdate = {
  id: Uuid
  name: string
}

export type ServiceDelete = {
  id: Uuid
}

export type ServiceReload = {
}

export type ServiceMigrate = {
  id: Uuid
}

export type ServiceContainers = {
  id: Uuid
}

export type ServiceComposeUp = {
  id: Uuid
}

export type ServiceComposeDown = {
  id: Uuid
}

// dto
export type ServiceContainer = {
  name: string
  status: string
  ports: string
}

