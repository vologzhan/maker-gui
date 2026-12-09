import { call } from '../http'
import type * as request from '../request/▶controller-name◀'
import type * as response from '../response/▶controller-name◀'

export const ▶controllerName◀ = {
⏩  ▶endpointName◀: (req: request.▶ControllerName◀▶EndpointName◀) => call<response.▶ControllerName◀▶EndpointName◀>('▶Endpoint➡Method◀', '▶Controller➡Path≔◀' + '▶Endpoint➡Path≔◀', req),⏪
}
