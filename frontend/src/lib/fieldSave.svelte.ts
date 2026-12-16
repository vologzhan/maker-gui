import { reportSaveError } from './actions'
import { adoptIncoming, autosave, resend } from './autosave'

export interface FieldSaveOptions<V> {
  confirm?: (next: V) => Promise<boolean>
  check?: (text: string) => string | null
  onsave: (value: V) => Promise<unknown>
}

export class FieldSave<V extends string | boolean> {
  shown = $state() as V
  error = $state<string | null>(null)
  busy = $state(false)
  private saved: V

  constructor(value: V, private options: () => FieldSaveOptions<V>) {
    this.shown = value
    this.saved = value
  }

  adopt(incoming: V) {
    const adopted = adoptIncoming(this.saved, incoming)
    if (!adopted) return
    this.shown = adopted.value
    this.saved = adopted.value
    this.error = null
  }

  save(next: V): Promise<void> {
    return this.send(next, autosave)
  }

  async review(): Promise<void> {
    if (!this.busy) await this.send(this.shown, resend)
  }

  private async send(next: V, write: typeof autosave<V>) {
    const { confirm, check, onsave } = this.options()
    this.shown = next
    const problem = check?.(String(next)) ?? null
    if (problem !== null) {
      this.error = problem
      return
    }
    if (confirm && next !== this.saved && !(await confirm(next))) {
      this.shown = this.saved
      this.error = null
      return
    }
    this.busy = true
    try {
      const outcome = await write(this.saved, next, onsave, reportSaveError)
      this.saved = outcome.saved
      this.error = outcome.error
      if (outcome.cancelled) this.shown = this.saved
    } finally {
      this.busy = false
    }
  }
}
