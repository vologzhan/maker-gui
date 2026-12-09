import { call } from '../http'
import type * as request from '../request/entity'
import type * as response from '../response/entity'

export const entity = {
  create: (req: request.EntityCreate) => call<response.EntityCreate>('Post', '/api/entity' + '/service/:service_id', req),
  update: (req: request.EntityUpdate) => call<response.EntityUpdate>('Put', '/api/entity' + '/:id', req),
  delete: (req: request.EntityDelete) => call<response.EntityDelete>('Delete', '/api/entity' + '/:id', req),
}
