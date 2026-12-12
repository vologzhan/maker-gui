import type { Time, Uuid } from '../types'

export type AttributeCreate = {
  errors: AttributeFieldError[]
}

export type AttributeUpdate = {
  errors: AttributeFieldError[]
}

export type AttributeName = {
  name: string
}

export type AttributeDelete = {
}

export type AttributeFieldError = {
  name: string
  message: string
}

