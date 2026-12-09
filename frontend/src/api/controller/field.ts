import { call } from '../http'
import type * as request from '../request/field'
import type * as response from '../response/field'

export const field = {
  create: (req: request.FieldCreate) => call<response.FieldCreate>('Post', '/api/field' + '/parent/:parent_id', req),
  update: (req: request.FieldUpdate) => call<response.FieldUpdate>('Put', '/api/field' + '/:id', req),
  delete: (req: request.FieldDelete) => call<response.FieldDelete>('Delete', '/api/field' + '/:id', req),
}
