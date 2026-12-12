import type { Time, Uuid } from '../types'

export type DtoCreate = {
  controller_id: Uuid
  id: Uuid
  name: string
  draft: boolean
}

export type DtoUpdate = {
  id: Uuid
  name: string
}

export type DtoDelete = {
  id: Uuid
  preview: boolean
  version: string
  choices: DtoLinkChoice[]
}

export type DtoFieldError = {
  name: string
  message: string
}

export type DtoLinkChoice = {
  id: Uuid
  action: string
}
