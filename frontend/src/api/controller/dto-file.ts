import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const dtoFile = {
  create: (req: request.DtoFileCreate) => call<response.DtoFileCreate>('Post', '/api/dto-file' + '/service/:service_id', req, request.DtoFileCreate),
  update: (req: request.DtoFileUpdate) => call<response.DtoFileUpdate>('Put', '/api/dto-file' + '/:id', req, request.DtoFileUpdate),
  delete: (req: request.DtoFileDelete) => call<response.DtoFileDelete>('Delete', '/api/dto-file' + '/:id', req, request.DtoFileDelete),
}
