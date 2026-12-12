import type { ServiceContainers } from '../../api/response/service'
import type { ComposeState } from '../compose.svelte'
import { TEXT } from '../dictionary'

export type StatusTone = 'ok' | 'starting' | 'error' | 'off'

export type DockerStatus = { tone: StatusTone; title: string; label: string }

export function composeVisible(status: ServiceContainers | null, failed: boolean): boolean {
  return failed || status?.has_compose === true
}

const status = (tone: StatusTone, title: string): DockerStatus => ({ tone, title, label: TEXT.dockerState[tone] })

const crashed = (text: string) => /^Exited \((?!0\))/.test(text)

export function dockerStatus(state: ComposeState): DockerStatus | null {
  const containers = state.status?.containers ?? []
  if (state.starting) return status('starting', TEXT.dockerStarting)
  if (state.failed || state.error !== '' || containers.some((c) => crashed(c.status))) return status('error', TEXT.dockerError)
  if (!state.status?.has_compose) return null
  if (containers.some((c) => c.status.includes('health: starting'))) return status('starting', TEXT.dockerStarting)
  if (containers.some((c) => c.status.startsWith('Up'))) return status('ok', TEXT.dockerRunning)
  return status('off', TEXT.dockerStopped)
}
