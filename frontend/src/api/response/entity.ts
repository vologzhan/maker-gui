import type { Time, Uuid } from '../types'

export type EntityCreate = {
  errors: EntityFieldError[]
}

export type EntityUpdate = {
  errors: EntityFieldError[]
  linked: EntityLinked | null
}

export type EntityDelete = {
  linked: EntityLinked | null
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
