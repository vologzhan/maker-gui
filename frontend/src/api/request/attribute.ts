import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type AttributeCreate = {
  entity_id: types.Uuid
  id: types.Uuid
  name_db: string
  default: string
  fk_table: string
  nullable: boolean
  primary_key: boolean
  type: string
  length: number
  unique: boolean
  ek_service: string
  ek_table: string
}

export const AttributeCreate: Sources<AttributeCreate> = {
  entity_id: 'path',
  id: 'body',
  name_db: 'body',
  default: 'body',
  fk_table: 'body',
  nullable: 'body',
  primary_key: 'body',
  type: 'body',
  length: 'body',
  unique: 'body',
  ek_service: 'body',
  ek_table: 'body',
}

export type AttributeUpdate = {
  id: types.Uuid
  name_db: string
  default: string
  fk_table: string
  nullable: boolean
  primary_key: boolean
  type: string
  length: number
  unique: boolean
  version: string
  choices: request.LinkChoice[]
  ek_service: string
  ek_table: string
}

export const AttributeUpdate: Sources<AttributeUpdate> = {
  id: 'path',
  name_db: 'body',
  default: 'body',
  fk_table: 'body',
  nullable: 'body',
  primary_key: 'body',
  type: 'body',
  length: 'body',
  unique: 'body',
  version: 'body',
  choices: 'body',
  ek_service: 'body',
  ek_table: 'body',
}

export type AttributeName = {
  entity_id: types.Uuid
  id: types.Uuid
  fk_table: string
  ek_service: string
  ek_table: string
}

export const AttributeName: Sources<AttributeName> = {
  entity_id: 'body',
  id: 'body',
  fk_table: 'body',
  ek_service: 'body',
  ek_table: 'body',
}

export type AttributeDelete = {
  id: types.Uuid
}

export const AttributeDelete: Sources<AttributeDelete> = {
  id: 'path',
}

