import type { Time, Uuid } from '../types'

export type TreeGet = {
  templates: string[]
  services: TreeService[]
}

// dto
export type TreeService = {
  id: Uuid
  name: string
  template: string
  has_entities: boolean
  has_controllers: boolean
  has_fields: boolean
  route_paths: boolean
  shared_types: boolean
  fixed: boolean
  entities: TreeEntity[]
  controllers: TreeController[]
}

// dto
export type TreeEntity = {
  id: Uuid
  name: string
  attributes: TreeAttribute[]
}

// dto
export type TreeAttribute = {
  id: Uuid
  name_db: string
  type_db: string
  default: string
  fk_table: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
  draft: boolean
  missing: string[]
}

// dto
export type TreeController = {
  id: Uuid
  name: string
  path: string
  endpoints: TreeEndpoint[]
  dtos: TreeDto[]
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
}

// dto
export type TreeDto = {
  id: Uuid
  name: string
  fields: TreeField[]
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
}

