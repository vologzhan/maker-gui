import type { Time, Uuid } from '../types'

export type TreeGet = {
  templates: string[]
  services: TreeService[]
  field_types: string[]
  column_types: string[]
}

export type TreeService = {
  id: Uuid
  name: string
  template: string
  has_entities: boolean
  has_controllers: boolean
  has_fields: boolean
  fixed: boolean
  entities: TreeEntity[]
  controllers: TreeController[]
  migration: TreeMigration | null
  has_migrations: boolean
  has_docker: boolean
}

export type TreeEntity = {
  id: Uuid
  name: string
  attributes: TreeAttribute[]
  m2m: boolean
  relations: TreeRelation[]
}

export type TreeAttribute = {
  id: Uuid
  name_db: string
  default: string
  fk_table: string
  fk_column: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
  draft: boolean
  missing: string[]
  type: string
  length: number
  error: string
  default_name: boolean
  unique: boolean
  link: boolean
  pk_row: boolean
}

export type TreeController = {
  id: Uuid
  name: string
  path: string
  endpoints: TreeEndpoint[]
  dtos: TreeDto[]
}

export type TreeEndpoint = {
  id: Uuid
  name: string
  method: string
  path: string
  full_path: string
  draft: boolean
  missing: string[]
  request: TreeField[]
  response: TreeField[]
}

export type TreeDto = {
  id: Uuid
  name: string
  fields: TreeField[]
  default_name: boolean
}

export type TreeField = {
  id: Uuid
  name: string
  type: string
  array: boolean
  optional: boolean
  source: string
  draft: boolean
  missing: string[]
  error: string
  default_name: boolean
}

export type TreeMigration = {
  name: string
  up: string
  down: string
}

export type TreeRelation = {
  id: Uuid
  name: string
  kind: string
  table: string
  join_from: string
  join_to: string
  placeholder: string
  warn: string
  missing: string[]
}

