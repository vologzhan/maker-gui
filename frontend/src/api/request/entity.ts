import type { Time, Uuid } from '../types'

export type EntityCreate = {
  service_id: Uuid
  id: Uuid
  name: string
  link_tables: string[]
  draft: boolean
}

export type EntityUpdate = {
  id: Uuid
  name: string
  m2m: boolean
  link_columns: Uuid[]
  link_tables: string[]
  version: string
  choices: EntityLinkChoice[]
}

export type EntityDelete = {
  id: Uuid
  preview: boolean
  version: string
  choices: EntityLinkChoice[]
}

export type EntityFieldError = {
  name: string
  message: string
}

export type EntityLinked = {
  version: string
  links: EntityLink[]
}

export type EntityLink = {
  id: Uuid
  text: string
  new_name: string
  m2m: boolean
  draft: boolean
  kind: string
  actions: string[]
  default: string
  causes: Uuid[]
  owner: Uuid | null
}

export type EntityLinkChoice = {
  id: Uuid
  action: string
}
