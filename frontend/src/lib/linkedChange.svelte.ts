import { TEXT } from './dictionary'
import { carryChoices, requestBody, type Choices, type NoteView } from './linkedRows'
import { errorText } from './toasts.svelte'
import type { LinkView } from './ui/ChoiceList.svelte'
import type { RemovedPart } from './ui/RemovedSummary.svelte'

export type LinkChoice = { id: string; action: string }

export type LinkedTexts = { title: string; text: string; warning?: string }

export type LinkedList = { version: string; links: LinkView[]; notes?: NoteView[]; texts?: LinkedTexts }

export type Submit = (version: string, choices: LinkChoice[]) => Promise<LinkedList | null>

export type LinkedRequest = {
  title: string
  text: string
  parts?: RemovedPart[]
  warning?: string
  requireName?: string | null
  confirmLabel: string
  confirmVariant?: 'primary' | 'danger'
  linked: LinkedList | null
  submit: Submit
}

type Active = {
  title: string
  text: string
  parts: RemovedPart[]
  warning: string
  requireName: string | null
  confirmLabel: string
  confirmVariant: 'primary' | 'danger'
  version: string
  links: LinkView[]
  notes: NoteView[]
  choices: Choices
  error: string
  busy: boolean
  gone: boolean
  submit: Submit
  done: (saved: boolean) => void
}

export const linkedChange = $state<{ active: Active | null }>({ active: null })

export function openLinked(request: LinkedRequest): Promise<boolean> {
  return new Promise((done) => {
    linkedChange.active = {
      title: request.title,
      text: request.text,
      parts: request.parts ?? [],
      warning: request.warning ?? '',
      requireName: request.requireName ?? null,
      confirmLabel: request.confirmLabel,
      confirmVariant: request.confirmVariant ?? 'primary',
      version: request.linked?.version ?? '',
      links: request.linked?.links ?? [],
      notes: request.linked?.notes ?? [],
      choices: {},
      error: '',
      busy: false,
      gone: false,
      submit: request.submit,
      done,
    }
  })
}

function finish(saved: boolean): void {
  const active = linkedChange.active
  linkedChange.active = null
  active?.done(saved)
}

export function setLinkChoices(next: Choices): void {
  if (linkedChange.active) linkedChange.active.choices = next
}

export function cancelLinked(): void {
  if (!linkedChange.active || linkedChange.active.busy) return
  finish(false)
}

export function markLinkedGone(): void {
  if (linkedChange.active) linkedChange.active.gone = true
}

export async function confirmLinked(): Promise<void> {
  const active = linkedChange.active
  if (!active || active.busy || active.gone) return
  active.busy = true
  active.error = ''
  try {
    const next = await active.submit(active.version, requestBody(active.links, active.choices))
    if (next === null) {
      finish(true)
      return
    }
    active.version = next.version
    active.links = next.links
    active.notes = next.notes ?? []
    if (next.texts) {
      active.title = next.texts.title
      active.text = next.texts.text
      active.warning = next.texts.warning ?? ''
    }
    active.choices = carryChoices(next.links, active.choices)
    active.error = TEXT.linksChanged
  } catch (error) {
    active.error = errorText(error)
  } finally {
    active.busy = false
  }
}
