import { call } from '../http'
import type * as request from '../request/relation'
import type * as response from '../response/relation'

export const relation = {
  update: (req: request.RelationUpdate) => call<response.RelationUpdate>('Put', '/api/relation' + '/:id', req),
}
