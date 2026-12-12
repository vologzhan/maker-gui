import type { Time, Uuid } from '../types'

export type DtoCreate = {
  errors: DtoFieldError[]
}

export type DtoUpdate = {
  errors: DtoFieldError[]
}

export type DtoDelete = {
  linked: DtoLinked | null
}

export type DtoFieldError = {
  name: string
  message: string
}

export type DtoLinked = {
  version: string
  links: DtoLink[]
}

export type DtoLink = {
  id: Uuid
  text: string
  draft: boolean
  kind: string
  actions: string[]
  default: string
  causes: Uuid[]
}
