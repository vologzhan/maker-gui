import type * as types from '../types'
import type * as response from '.'

export type AttributeCreate = {
  errors: response.FieldError[]
}

export type AttributeUpdate = {
  errors: response.FieldError[]
  linked: response.AttributeLinked | null
}

export type AttributeName = {
  name: string
}

export type AttributeLinked = {
  version: string
  links: response.Link[]
  pk_name: string
  pk_type: string
  recreated: number
  not_null: boolean
  external: response.LinkNote[]
}

