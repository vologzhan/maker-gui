import { service } from '../api/controller/service'
import type { ServiceContainers } from '../api/response/service'
import { errorText } from './toasts.svelte'

export type ComposeState = {
  status: ServiceContainers | null
  failed: boolean
  busy: boolean
  starting: boolean
  error: string
}

const BLANK: ComposeState = { status: null, failed: false, busy: false, starting: false, error: '' }

const POLL_MS = 2000

const healthStarting = (status: ServiceContainers) => status.containers.some((c) => c.status.includes('health: starting'))

export class ComposeStore {
  private states = $state<Record<string, ComposeState>>({})

  of(id: string): ComposeState {
    return this.states[id] ?? BLANK
  }

  private patch(id: string, change: Partial<ComposeState>): void {
    this.states[id] = { ...this.of(id), ...change }
  }

  private requested = new Set<string>()

  ensure(id: string): void {
    if (this.requested.has(id)) return
    this.requested.add(id)
    void this.load(id)
  }

  async load(id: string): Promise<void> {
    this.requested.add(id)
    try {
      const status = await service.containers({ id })
      this.patch(id, { status, failed: false })
      if (healthStarting(status)) this.poll(id)
    } catch (e) {
      this.patch(id, { status: null, failed: true, error: errorText(e) })
    }
  }

  private polling = new Set<string>()

  private poll(id: string): void {
    if (this.polling.has(id)) return
    this.polling.add(id)
    setTimeout(() => {
      this.polling.delete(id)
      if (!this.of(id).busy) void this.load(id)
    }, POLL_MS)
  }

  async whileStarting<T>(id: string, command: () => Promise<T>): Promise<T> {
    this.patch(id, { starting: true })
    try {
      return await command()
    } finally {
      this.patch(id, { starting: false })
    }
  }

  refresh(id: string): Promise<void> {
    this.patch(id, { error: '' })
    return this.load(id)
  }

  private async run(id: string, command: () => Promise<unknown>): Promise<void> {
    this.patch(id, { busy: true, error: '' })
    try {
      await command()
      await this.load(id)
    } catch (e) {
      this.patch(id, { error: errorText(e) })
    } finally {
      this.patch(id, { busy: false })
    }
  }

  up(id: string): Promise<void> {
    return this.whileStarting(id, () => this.run(id, () => service.composeUp({ id })))
  }

  down(id: string): Promise<void> {
    return this.run(id, () => service.composeDown({ id }))
  }
}

export const composeStore = new ComposeStore()
