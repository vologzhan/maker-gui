import { call } from '../http'
import * as request from '../request'
import type * as response from '../response'

export const ▶controllerName◀ = {
⏩  ▶endpointName◀: (▶Endpoint➡HasRequest↔req: request.▶Endpoint➡RequestTs◀◀) => call<▶Endpoint➡ResponseTs◀>('▶Endpoint➡Method◀', '▶Controller➡Path≔◀' + '▶Endpoint➡Path≔◀'▶Endpoint➡HasRequest↔, req, request.▶Endpoint➡RequestTs◀◀),⏪
}
