import type { Time, Uuid } from '../types'

export type FieldCreate = {
  parent_id: Uuid
  id: Uuid
  part: string
  name: string
  type: string
  array: boolean
  optional: boolean
  source: string
  draft: boolean
}

export type FieldUpdate = {
  id: Uuid
  name: string
  type: string
  array: boolean
  optional: boolean
  source: string
}

export type FieldDelete = {
  id: Uuid
}

export type FieldFieldError = {
  name: string
  message: string
}

