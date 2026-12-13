import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const tree = {
  get: () => call<response.TreeGet>('Get', '/api/tree' + ''),
}
