import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const field = {
  create: (req: request.FieldCreate) => call<response.FieldCreate>('Post', '/api/field' + '/dto/:parent_id', req, request.FieldCreate),
  update: (req: request.FieldUpdate) => call<response.FieldUpdate>('Put', '/api/field' + '/:id', req, request.FieldUpdate),
  delete: (req: request.FieldDelete) => call<response.FieldDelete>('Delete', '/api/field' + '/:id', req, request.FieldDelete),
}
