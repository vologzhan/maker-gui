import type { ServiceContainers } from '../../api/response/service'

export function composeVisible(status: ServiceContainers | null, failed: boolean): boolean {
  return failed || status?.has_compose === true
}

export function composeErrorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}
