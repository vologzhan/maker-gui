import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const client = {
  create: (req: request.ClientCreate) => call<response.ClientCreate>('Post', '/api/client' + '/service/:service_id', req, request.ClientCreate),
  update: (req: request.ClientUpdate) => call<response.ClientUpdate>('Put', '/api/client' + '/:id', req, request.ClientUpdate),
  selection: (req: request.ClientSelection) => call<response.ClientSelection>('Put', '/api/client' + '/:id/selection', req, request.ClientSelection),
  refresh: (req: request.ClientRefresh) => call<response.ClientRefresh>('Post', '/api/client' + '/:id/refresh', req, request.ClientRefresh),
  delete: (req: request.ClientDelete) => call<void>('Delete', '/api/client' + '/:id', req, request.ClientDelete),
}
