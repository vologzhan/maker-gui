import { call } from '../http'
import type * as request from '../request/attribute'
import type * as response from '../response/attribute'

export const attribute = {
  create: (req: request.AttributeCreate) => call<response.AttributeCreate>('Post', '/api/attribute' + '/entity/:entity_id', req),
  name: (req: request.AttributeName) => call<response.AttributeName>('Post', '/api/attribute' + '/name', req),
  update: (req: request.AttributeUpdate) => call<response.AttributeUpdate>('Put', '/api/attribute' + '/:id', req),
  delete: (req: request.AttributeDelete) => call<response.AttributeDelete>('Delete', '/api/attribute' + '/:id', req),
}
