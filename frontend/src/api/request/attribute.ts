import type { Time, Uuid } from '../types'

export type AttributeCreate = {
  entity_id: Uuid
  id: Uuid
  name_db: string
  type_db: string
  default: string
  fk_table: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
}

export type AttributeUpdate = {
  id: Uuid
  name_db: string
  type_db: string
  default: string
  fk_table: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
}

export type AttributeDelete = {
  id: Uuid
}

