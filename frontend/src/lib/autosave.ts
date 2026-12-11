import { HttpError } from '../api/http'

export type FieldKind = 'text' | 'select' | 'checkbox'

export interface SaveOutcome<V> {
  saved: V
  error: string | null
}

export function commitPolicy(kind: FieldKind): 'blur' | 'change' {
  return kind === 'text' ? 'blur' : 'change'
}

export function isUnsendable<V>(next: V, required: boolean): boolean {
  return required && (next as unknown) === ''
}

export async function autosave<V>(
  saved: V,
  next: V,
  send: (value: V) => Promise<unknown>,
  onOtherError: (error: unknown) => void,
  required = false,
): Promise<SaveOutcome<V>> {
  if (next === saved || isUnsendable(next, required)) return { saved, error: null }
  try {
    await send(next)
    return { saved: next, error: null }
  } catch (error) {
    if (error instanceof HttpError && error.status === 400) return { saved, error: error.message }
    onOtherError(error)
    return { saved, error: null }
  }
}

export function adoptIncoming<V>(saved: V, incoming: V): { value: V } | null {
  return incoming === saved ? null : { value: incoming }
}
