import { ApiError } from './api'

export interface Toast {
  id: number
  kind: 'ok' | 'error'
  text: string
}

export const toasts = $state<Toast[]>([])

/** version растёт, когда сервер перечитал исходники: прежние id недействительны. */
export const sources = $state({ version: 0 })

export function sourcesReloaded() {
  sources.version++
}

let seq = 0

export function notify(text: string, kind: Toast['kind'] = 'ok') {
  const id = ++seq
  toasts.push({ id, kind, text })
  // на экране не больше 4 уведомлений
  if (toasts.length > 4) toasts.splice(0, toasts.length - 4)
  setTimeout(() => dismiss(id), kind === 'error' ? 8000 : 2500)
}

export function dismiss(id: number) {
  const i = toasts.findIndex((t) => t.id === id)
  if (i !== -1) toasts.splice(i, 1)
}

/** Выполняет запрос к API; ошибку показывает уведомлением. true — успех. */
export async function run(action: () => Promise<unknown>, ok?: string): Promise<boolean> {
  try {
    await action()
    if (ok) notify(ok)
    return true
  } catch (e) {
    if (e instanceof ApiError && e.status === 409 && e.message.includes('sources were reloaded')) {
      notify('Файл изменён вне maker-gui, изменение не записано. Данные перечитаны — повторите действие.', 'error')
      sourcesReloaded()
      return false
    }
    notify(e instanceof Error ? e.message : String(e), 'error')
    return false
  }
}
