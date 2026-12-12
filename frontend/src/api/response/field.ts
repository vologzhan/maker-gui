import type { Time, Uuid } from '../types'

export type FieldCreate = {
  errors: FieldFieldError[]
}

export type FieldUpdate = {
  errors: FieldFieldError[]
}

export type FieldDelete = {
}

export type FieldFieldError = {
  name: string
  message: string
}

