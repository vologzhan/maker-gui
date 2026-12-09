import { call } from '../http'
import type * as request from '../request/dto'
import type * as response from '../response/dto'

export const dto = {
  create: (req: request.DtoCreate) => call<response.DtoCreate>('Post', '/api/dto' + '/controller/:controller_id', req),
  update: (req: request.DtoUpdate) => call<response.DtoUpdate>('Put', '/api/dto' + '/:id', req),
  delete: (req: request.DtoDelete) => call<response.DtoDelete>('Delete', '/api/dto' + '/:id', req),
}
