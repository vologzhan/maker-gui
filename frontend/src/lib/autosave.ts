import { HttpError } from '../api/http'

export type FieldKind = 'text' | 'select' | 'checkbox'

export interface SaveOutcome<V> {
  saved: V
  error: string | null
  cancelled?: true
}

export class Cancelled extends Error {}

export function commitPolicy(kind: FieldKind): 'blur' | 'change' {
  return kind === 'text' ? 'blur' : 'change'
}

export interface ReportOutcome {
  ok: boolean
  error: string | null
  cancelled?: true
}

// Общий путь записи: и обычное сохранение, и «Review changes» идут через него.
// Ошибка 400 возвращается текстом для поля, отмена окна гасится, остальное уходит в onOtherError.
export async function saveReported(op: () => Promise<unknown>, onOtherError: (error: unknown) => void): Promise<ReportOutcome> {
  try {
    await op()
    return { ok: true, error: null }
  } catch (error) {
    if (error instanceof Cancelled) return { ok: false, error: null, cancelled: true }
    if (error instanceof HttpError && error.status === 400) return { ok: false, error: error.message }
    onOtherError(error)
    return { ok: false, error: null }
  }
}

export async function resend<V>(
  saved: V,
  next: V,
  send: (value: V) => Promise<unknown>,
  onOtherError: (error: unknown) => void,
): Promise<SaveOutcome<V>> {
  const outcome = await saveReported(() => send(next), onOtherError)
  if (outcome.ok) return { saved: next, error: null }
  return { saved, error: outcome.error, cancelled: outcome.cancelled }
}

export function autosave<V>(
  saved: V,
  next: V,
  send: (value: V) => Promise<unknown>,
  onOtherError: (error: unknown) => void,
): Promise<SaveOutcome<V>> {
  if (next === saved) return Promise.resolve({ saved, error: null })
  return resend(saved, next, send, onOtherError)
}

export function adoptIncoming<V>(saved: V, incoming: V): { value: V } | null {
  return incoming === saved ? null : { value: incoming }
}
