import type * as types from '../types'
import type * as response from '.'

export type Link = {
  id: types.Uuid
  text: string
  new_name: string
  m2m: boolean
  draft: boolean
  kind: string
  actions: string[]
  default: string
  causes: types.Uuid[]
  owner: types.Uuid | null
  used_by: string[]
  service: string
}

export type LinkNote = {
  id: types.Uuid
  kind: string
  text: string
  causes: types.Uuid[]
  service: string
}

export type LinkList = {
  version: string
  links: response.Link[]
  endpoints: response.LinkNote[]
  manual: response.LinkNote[]
  external: response.LinkNote[]
}

