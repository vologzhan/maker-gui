import { call } from '../http'
import type * as request from '../request/controller'
import type * as response from '../response/controller'

export const controller = {
  create: (req: request.ControllerCreate) => call<response.ControllerCreate>('Post', '/api/controller' + '/service/:service_id', req),
  update: (req: request.ControllerUpdate) => call<response.ControllerUpdate>('Put', '/api/controller' + '/:id', req),
  delete: (req: request.ControllerDelete) => call<response.ControllerDelete>('Delete', '/api/controller' + '/:id', req),
}
