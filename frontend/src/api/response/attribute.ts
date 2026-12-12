import type { Time, Uuid } from '../types'

export type AttributeCreate = {
  errors: AttributeFieldError[]
}

export type AttributeUpdate = {
  errors: AttributeFieldError[]
  linked: AttributeLinked | null
}

export type AttributeName = {
  name: string
}

export type AttributeDelete = {
}

export type AttributeFieldError = {
  name: string
  message: string
}

export type AttributeLinked = {
  version: string
  links: AttributeLink[]
  pk_name: string
  pk_type: string
  recreated: number
  not_null: boolean
}

export type AttributeLink = {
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

export type AttributeLinkChoice = {
  id: Uuid
  action: string
}
