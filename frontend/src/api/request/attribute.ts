import type { Time, Uuid } from '../types'

export type AttributeCreate = {
  entity_id: Uuid
  id: Uuid
  name_db: string
  default: string
  fk_table: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
  type: string
  length: number
}

export type AttributeUpdate = {
  id: Uuid
  name_db: string
  default: string
  fk_table: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
  type: string
  length: number
}

export type AttributeDelete = {
  id: Uuid
}

