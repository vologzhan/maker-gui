import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const entity = {
  create: (req: request.EntityCreate) => call<response.EntityCreate>('Post', '/api/entity' + '/service/:service_id', req, request.EntityCreate),
  update: (req: request.EntityUpdate) => call<response.EntityUpdate>('Put', '/api/entity' + '/:id', req, request.EntityUpdate),
  delete: (req: request.EntityDelete) => call<response.EntityDelete>('Delete', '/api/entity' + '/:id', req, request.EntityDelete),
}
