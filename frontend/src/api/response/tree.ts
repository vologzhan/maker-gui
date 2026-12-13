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
  saved_name: string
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
  draft: boolean
  errors: TreeFieldError[]
}

export type TreeEntity = {
  id: Uuid
  name: string
  saved_name: string
  attributes: TreeAttribute[]
  m2m: boolean
  link_columns: Uuid[]
  link_tables: string[]
  relations: TreeRelation[]
  draft: boolean
  errors: TreeFieldError[]
}

export type TreeAttribute = {
  id: Uuid
  name_db: string
  saved_name: string
  saved_type: string
  default: string
  fk_table: string
  fk_column: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
  draft: boolean
  type: string
  length: number
  unique: boolean
  link: boolean
  pk_row: boolean
  errors: TreeFieldError[]
}

export type TreeController = {
  id: Uuid
  name: string
  saved_name: string
  path: string
  endpoints: TreeEndpoint[]
  dtos: TreeDto[]
  draft: boolean
  errors: TreeFieldError[]
}

export type TreeEndpoint = {
  id: Uuid
  name: string
  saved_name: string
  method: string
  path: string
  full_path: string
  draft: boolean
  request: TreeField[]
  response: TreeField[]
  errors: TreeFieldError[]
}

export type TreeDto = {
  id: Uuid
  name: string
  saved_name: string
  fields: TreeField[]
  draft: boolean
  errors: TreeFieldError[]
}

export type TreeField = {
  id: Uuid
  name: string
  saved_name: string
  type: string
  array: boolean
  optional: boolean
  source: string
  draft: boolean
  errors: TreeFieldError[]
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
  errors: TreeFieldError[]
}

export type TreeFieldError = {
  name: string
  message: string
}

