import type * as types from '../types'
import type * as response from '.'

export type TreeGet = {
  templates: string[]
  services: response.TreeService[]
  field_types: string[]
  column_types: string[]
}

export type TreeService = {
  id: types.Uuid
  name: string
  saved_name: string
  template: string
  has_entities: boolean
  has_api: boolean
  fixed: boolean
  entities: response.TreeEntity[]
  controllers: response.TreeController[]
  migration: response.TreeMigration | null
  has_migrations: boolean
  has_docker: boolean
  draft: boolean
  errors: response.FieldError[]
  requests: response.TreeDtoFile[]
  responses: response.TreeDtoFile[]
  has_clients: boolean
  clients: response.TreeClient[]
}

export type TreeEntity = {
  id: types.Uuid
  name: string
  saved_name: string
  attributes: response.TreeAttribute[]
  m2m: boolean
  link_columns: types.Uuid[]
  link_tables: string[]
  relations: response.TreeRelation[]
  draft: boolean
  errors: response.FieldError[]
}

export type TreeAttribute = {
  id: types.Uuid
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
  errors: response.FieldError[]
  ek_service: string
  ek_table: string
  ek_column: string
  ek_type: string
}

export type TreeController = {
  id: types.Uuid
  name: string
  saved_name: string
  path: string
  endpoints: response.TreeEndpoint[]
  draft: boolean
  errors: response.FieldError[]
}

export type TreeEndpoint = {
  id: types.Uuid
  name: string
  saved_name: string
  method: string
  path: string
  full_path: string
  draft: boolean
  request_id: types.Uuid|null
  response_id: types.Uuid|null
  errors: response.FieldError[]
  source_id: types.Uuid | null
  timeout_ms: number | null
  retries: number | null
}

export type TreeDto = {
  id: types.Uuid
  name: string
  saved_name: string
  fields: response.TreeField[]
  draft: boolean
  errors: response.FieldError[]
  source_id: types.Uuid | null
}

export type TreeField = {
  id: types.Uuid
  name: string
  saved_name: string
  type: string
  array: boolean
  optional: boolean
  header: string
  draft: boolean
  errors: response.FieldError[]
  from_path: boolean
  from_header: boolean
  from_body: boolean
  from_query: boolean
  dto_id: types.Uuid | null
  source_id: types.Uuid | null
}

export type TreeMigration = {
  name: string
  up: string
  down: string
}

export type TreeRelation = {
  id: types.Uuid
  name: string
  kind: string
  table: string
  join_from: string
  join_to: string
  placeholder: string
  warn: string
  errors: response.FieldError[]
}

export type TreeDtoFile = {
  id: types.Uuid
  name: string
  saved_name: string
  dtos: response.TreeDto[]
  draft: boolean
  errors: response.FieldError[]
}

export type TreeStale = {
  kind: string
  change: string
  text: string
}

export type TreeClient = {
  id: types.Uuid
  name: string
  saved_name: string
  source: string
  source_id: types.Uuid | null
  url: string
  timeout_ms: number
  retries: number
  endpoints: response.TreeEndpoint[]
  requests: response.TreeDtoFile[]
  responses: response.TreeDtoFile[]
  stale: response.TreeStale[]
  draft: boolean
  errors: response.FieldError[]
}

