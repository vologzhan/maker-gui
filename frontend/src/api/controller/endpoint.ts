import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const endpoint = {
  create: (req: request.EndpointCreate) => call<response.EndpointCreate>('Post', '/api/endpoint' + '/controller/:controller_id', req, request.EndpointCreate),
  update: (req: request.EndpointUpdate) => call<response.EndpointUpdate>('Put', '/api/endpoint' + '/:id', req, request.EndpointUpdate),
  delete: (req: request.EndpointDelete) => call<response.EndpointDelete>('Delete', '/api/endpoint' + '/:id', req, request.EndpointDelete),
}
