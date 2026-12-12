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

export async function autosave<V>(
  saved: V,
  next: V,
  send: (value: V) => Promise<unknown>,
  onOtherError: (error: unknown) => void,
): Promise<SaveOutcome<V>> {
  if (next === saved) return { saved, error: null }
  try {
    await send(next)
    return { saved: next, error: null }
  } catch (error) {
    if (error instanceof Cancelled) return { saved, error: null, cancelled: true }
    if (error instanceof HttpError && error.status === 400) return { saved, error: error.message }
    onOtherError(error)
    return { saved, error: null }
  }
}

export function adoptIncoming<V>(saved: V, incoming: V): { value: V } | null {
  return incoming === saved ? null : { value: incoming }
}
