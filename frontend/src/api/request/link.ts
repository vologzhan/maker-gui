import type { Sources } from '../http'
import type * as types from '../types'
import type * as request from '.'

export type LinkChoice = {
  id: types.Uuid
  action: string
}

export const LinkChoice: Sources<LinkChoice> = {
  id: 'body',
  action: 'body',
}

