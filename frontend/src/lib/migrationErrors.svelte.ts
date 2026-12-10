/**
 * Вывод последнего неуспешного применения миграций по id сервиса (показывается в плашке).
 * Хранится в localStorage: ошибка не пропадает после перезагрузки страницы.
 */
const STORAGE_KEY = 'maker-gui:migration-errors'

function load(): Record<string, string> {
  try {
    const raw = globalThis.localStorage?.getItem(STORAGE_KEY)
    return raw ? (JSON.parse(raw) as Record<string, string>) : {}
  } catch {
    return {}
  }
}

export const migrationErrors = $state<Record<string, string>>(load())

/** Записать (message — текст) или сбросить (null) ошибку сервиса; сохраняется в localStorage. */
export function setMigrationError(id: string, message: string | null): void {
  if (message === null) delete migrationErrors[id]
  else migrationErrors[id] = message
  try {
    globalThis.localStorage?.setItem(STORAGE_KEY, JSON.stringify(migrationErrors))
  } catch {
    // хранилище недоступно (приватный режим, квота) — ошибка остаётся до перезагрузки
  }
}
