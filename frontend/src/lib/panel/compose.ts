import type { ServiceContainers } from '../../api/response/service'

export function composeVisible(status: ServiceContainers | null, failed: boolean): boolean {
  return failed || status?.has_compose === true
}
