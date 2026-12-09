import { call } from '../http'
import type * as request from '../request/tree'
import type * as response from '../response/tree'

export const tree = {
  get: (req: request.TreeGet) => call<response.TreeGet>('Get', '/api/tree' + '', req),
}
