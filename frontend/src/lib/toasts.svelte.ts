import { HttpError } from '../api/http'

export interface Toast {
  id: number
  text: string
}

const LIFETIME_MS = 6000
let nextId = 1

/** Очередь тостов для ошибок API. */
export const toasts = $state<Toast[]>([])

export function dismiss(id: number): void {
  const i = toasts.findIndex((t) => t.id === id)
  if (i >= 0) toasts.splice(i, 1)
}

export function notify(text: string): void {
  const id = nextId++
  toasts.push({ id, text })
  setTimeout(() => dismiss(id), LIFETIME_MS)
}

/** Ошибка API (или любая другая) — в тост. */
export function notifyError(error: unknown): void {
  const text = error instanceof HttpError || error instanceof Error ? error.message : String(error)
  notify(text)
}
