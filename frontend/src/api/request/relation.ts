import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type RelationUpdate = {
  id: types.Uuid
  name: string
}

export const RelationUpdate: Sources<RelationUpdate> = {
  id: 'path',
  name: 'body',
}

