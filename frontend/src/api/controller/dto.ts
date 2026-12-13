import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const dto = {
  create: (req: request.DtoCreate) => call<response.DtoCreate>('Post', '/api/dto' + '/file/:file_id', req, request.DtoCreate),
  update: (req: request.DtoUpdate) => call<response.DtoUpdate>('Put', '/api/dto' + '/:id', req, request.DtoUpdate),
  delete: (req: request.DtoDelete) => call<response.DtoDelete>('Delete', '/api/dto' + '/:id', req, request.DtoDelete),
  createForEndpoint: (req: request.DtoCreateForEndpoint) => call<void>('Post', '/api/dto' + '/endpoint/:endpoint_id', req, request.DtoCreateForEndpoint),
  name: (req: request.DtoName) => call<response.DtoName>('Post', '/api/dto' + '/name', req, request.DtoName),
}
