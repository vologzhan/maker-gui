import { service } from '../api/controller/service'
import type { ServiceContainers } from '../api/response/service'
import { errorText } from './toasts.svelte'

export type ComposeState = {
  status: ServiceContainers | null
  failed: boolean
  busy: boolean
  error: string
}

const BLANK: ComposeState = { status: null, failed: false, busy: false, error: '' }

export class ComposeStore {
  private states = $state<Record<string, ComposeState>>({})

  of(id: string): ComposeState {
    return this.states[id] ?? BLANK
  }

  private patch(id: string, change: Partial<ComposeState>): void {
    this.states[id] = { ...this.of(id), ...change }
  }

  async load(id: string): Promise<void> {
    try {
      const status = await service.containers({ id })
      this.patch(id, { status, failed: false })
    } catch (e) {
      this.patch(id, { status: null, failed: true, error: errorText(e) })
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
    return this.run(id, () => service.composeUp({ id }))
  }

  down(id: string): Promise<void> {
    return this.run(id, () => service.composeDown({ id }))
  }
}

export const composeStore = new ComposeStore()
