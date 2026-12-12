export interface Toast {
  id: number
  text: string
  error: boolean
}

const LIFETIME_MS = 6000
let nextId = 1

export const toasts = $state<Toast[]>([])

export function dismiss(id: number): void {
  const i = toasts.findIndex((t) => t.id === id)
  if (i >= 0) toasts.splice(i, 1)
}

function show(text: string, error: boolean): void {
  const id = nextId++
  toasts.push({ id, text, error })
  setTimeout(() => dismiss(id), LIFETIME_MS)
}

export function notify(text: string): void {
  show(text, false)
}

export function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

export function notifyError(error: unknown): void {
  show(errorText(error), true)
}
