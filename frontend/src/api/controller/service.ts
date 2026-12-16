import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const service = {
  create: (req: request.ServiceCreate) => call<response.ServiceCreate>('Post', '/api/service' + '', req, request.ServiceCreate),
  update: (req: request.ServiceUpdate) => call<response.ServiceUpdate>('Put', '/api/service' + '/:id', req, request.ServiceUpdate),
  delete: (req: request.ServiceDelete) => call<response.ServiceDelete>('Delete', '/api/service' + '/:id', req, request.ServiceDelete),
  reload: () => call<void>('Post', '/api/service' + '/reload'),
  migrate: (req: request.ServiceMigrate) => call<void>('Post', '/api/service' + '/:id/migrate', req, request.ServiceMigrate),
  containers: (req: request.ServiceContainers) => call<response.ServiceContainers>('Get', '/api/service' + '/:id/containers', req, request.ServiceContainers),
  composeUp: (req: request.ServiceComposeUp) => call<void>('Post', '/api/service' + '/:id/compose-up', req, request.ServiceComposeUp),
  composeDown: (req: request.ServiceComposeDown) => call<void>('Post', '/api/service' + '/:id/compose-down', req, request.ServiceComposeDown),
}
