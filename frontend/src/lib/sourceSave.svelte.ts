import { reportSaveError } from './actions'
import { saveReported } from './autosave'
import type { SourceFlags } from './fieldType'

export type SourceChange = Partial<SourceFlags & { header: string }>

export interface SourceSaveOptions {
  sources: SourceFlags
  onsave: (change: SourceChange) => Promise<unknown>
}

const flagsOf = (s: SourceFlags): SourceFlags => ({ from_path: s.from_path, from_header: s.from_header, from_body: s.from_body, from_query: s.from_query })

export class SourceSave {
  shown = $state() as SourceFlags
  error = $state<string | null>(null)
  private pending = 0

  constructor(sources: SourceFlags, private options: () => SourceSaveOptions) {
    this.shown = flagsOf(sources)
  }

  adopt(incoming: SourceFlags) {
    this.shown = flagsOf(incoming)
  }

  toggle(flag: keyof SourceFlags, checked: boolean): Promise<void> {
    this.shown = { ...this.shown, [flag]: checked }
    return this.save({ [flag]: checked })
  }

  saveHeader(header: string): Promise<unknown> {
    return this.write({ header })
  }

  async review(): Promise<void> {
    if (this.pending === 0) await this.save({})
  }

  private async save(change: SourceChange) {
    const outcome = await saveReported(() => this.write(change), reportSaveError)
    this.error = outcome.error
    if (!outcome.ok) this.adopt(this.options().sources)
  }

  private async write(change: SourceChange) {
    this.pending += 1
    try {
      return await this.options().onsave(change)
    } finally {
      this.pending -= 1
    }
  }
}
