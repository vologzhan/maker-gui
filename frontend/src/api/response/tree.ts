import type { Time, Uuid } from '../types'

export type TreeGet = {
  templates: string[]
  services: TreeService[]
  field_types: string[]
  column_types: string[]
}

// dto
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
  default_name: boolean
  migration: TreeMigration | null
  has_migrations: boolean
}

// dto
export type TreeEntity = {
  id: Uuid
  name: string
  attributes: TreeAttribute[]
  default_name: boolean
  m2m: boolean
  relations: TreeRelation[]
}

// dto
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

// dto
export type TreeController = {
  id: Uuid
  name: string
  path: string
  endpoints: TreeEndpoint[]
  dtos: TreeDto[]
  default_name: boolean
}

// dto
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
  default_name: boolean
}

// dto
export type TreeDto = {
  id: Uuid
  name: string
  fields: TreeField[]
  default_name: boolean
}

// dto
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

// dto
export type TreeMigration = {
  name: string
  up: string
  down: string
}

// dto
export type TreeRelation = {
  id: Uuid
  name: string
  kind: string
  table: string
  via: string
  placeholder: string
  /** Причина предупреждения у условного автоимени: numbered, self, suffix, collision; пусто — нет. */
  warn: string
  missing: string[]
}

