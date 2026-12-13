import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const attribute = {
  create: (req: request.AttributeCreate) => call<response.AttributeCreate>('Post', '/api/attribute' + '/entity/:entity_id', req, request.AttributeCreate),
  name: (req: request.AttributeName) => call<response.AttributeName>('Post', '/api/attribute' + '/name', req, request.AttributeName),
  update: (req: request.AttributeUpdate) => call<response.AttributeUpdate>('Put', '/api/attribute' + '/:id', req, request.AttributeUpdate),
  delete: (req: request.AttributeDelete) => call<void>('Delete', '/api/attribute' + '/:id', req, request.AttributeDelete),
}
