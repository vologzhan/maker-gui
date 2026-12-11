import { HttpError } from '../api/http'

export type FieldKind = 'text' | 'select' | 'checkbox'

export interface SaveOutcome<V> {
  /** Последнее сохранённое на сервере значение. */
  saved: V
  /** Текст ошибки 400 для поля; null — ошибки нет. */
  error: string | null
}

/**
 * Когда сохранять (FAQ 14): текст — по потере фокуса или Enter («blur»),
 * select и checkbox — сразу при изменении («change»).
 */
export function commitPolicy(kind: FieldKind): 'blur' | 'change' {
  return kind === 'text' ? 'blur' : 'change'
}

/** Пустое значение обязательного поля не отправляется (№21): поле остаётся пустым, сохранённое не меняется. */
export function isUnsendable<V>(next: V, required: boolean): boolean {
  return required && (next as unknown) === ''
}

/**
 * Сохраняет поле, если значение изменилось. Ошибка 400 — неверный формат: значение
 * не сохраняется, поле получает текст ошибки. Прочие ошибки уходят в onOtherError.
 */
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

/**
 * Значение пришло извне (дерево перечитано, в том числе после 409): если оно отличается
 * от сохранённого, поле принимает его. Возвращает null, если брать нечего (FAQ 23).
 */
export function adoptIncoming<V>(saved: V, incoming: V): { value: V } | null {
  return incoming === saved ? null : { value: incoming }
}
