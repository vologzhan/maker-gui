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

