import { call } from '../http'
import type * as request from '../request/endpoint'
import type * as response from '../response/endpoint'

export const endpoint = {
  create: (req: request.EndpointCreate) => call<response.EndpointCreate>('Post', '/api/endpoint' + '/controller/:controller_id', req),
  update: (req: request.EndpointUpdate) => call<response.EndpointUpdate>('Put', '/api/endpoint' + '/:id', req),
  delete: (req: request.EndpointDelete) => call<response.EndpointDelete>('Delete', '/api/endpoint' + '/:id', req),
}
