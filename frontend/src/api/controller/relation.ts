import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const relation = {
  update: (req: request.RelationUpdate) => call<void>('Put', '/api/relation' + '/:id', req, request.RelationUpdate),
}
