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

