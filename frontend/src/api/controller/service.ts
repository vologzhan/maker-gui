import { call } from '../http'
import type * as request from '../request/service'
import type * as response from '../response/service'

export const service = {
  create: (req: request.ServiceCreate) => call<response.ServiceCreate>('Post', '/api/service' + '', req),
  update: (req: request.ServiceUpdate) => call<response.ServiceUpdate>('Put', '/api/service' + '/:id', req),
  delete: (req: request.ServiceDelete) => call<response.ServiceDelete>('Delete', '/api/service' + '/:id', req),
  reload: (req: request.ServiceReload) => call<response.ServiceReload>('Post', '/api/service' + '/reload', req),
  migrate: (req: request.ServiceMigrate) => call<response.ServiceMigrate>('Post', '/api/service' + '/:id/migrate', req),
  containers: (req: request.ServiceContainers) => call<response.ServiceContainers>('Get', '/api/service' + '/:id/containers', req),
  composeUp: (req: request.ServiceComposeUp) => call<response.ServiceComposeUp>('Post', '/api/service' + '/:id/compose-up', req),
  composeDown: (req: request.ServiceComposeDown) => call<response.ServiceComposeDown>('Post', '/api/service' + '/:id/compose-down', req),
}
