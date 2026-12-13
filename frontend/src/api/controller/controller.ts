import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const controller = {
  create: (req: request.ControllerCreate) => call<response.ControllerCreate>('Post', '/api/controller' + '/service/:service_id', req, request.ControllerCreate),
  update: (req: request.ControllerUpdate) => call<response.ControllerUpdate>('Put', '/api/controller' + '/:id', req, request.ControllerUpdate),
  delete: (req: request.ControllerDelete) => call<response.ControllerDelete>('Delete', '/api/controller' + '/:id', req, request.ControllerDelete),
}
