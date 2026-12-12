import type { Time, Uuid } from '../types'

export type AttributeCreate = {
  entity_id: Uuid
  id: Uuid
  name_db: string
  default: string
  fk_table: string
  nullable: boolean
  primary_key: boolean
  type: string
  length: number
  unique: boolean
}

export type AttributeUpdate = {
  id: Uuid
  name_db: string
  default: string
  fk_table: string
  nullable: boolean
  primary_key: boolean
  type: string
  length: number
  unique: boolean
  version: string
  choices: AttributeLinkChoice[]
}

export type AttributeName = {
  entity_id: Uuid
  id: Uuid
  fk_table: string
}

export type AttributeDelete = {
  id: Uuid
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
