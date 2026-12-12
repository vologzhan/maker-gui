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

export function setMigrationError(id: string, message: string | null): void {
  if (message === null) delete migrationErrors[id]
  else migrationErrors[id] = message
  try {
    globalThis.localStorage?.setItem(STORAGE_KEY, JSON.stringify(migrationErrors))
  } catch {
  }
}

export const migrationBusy = $state<Record<string, boolean>>({})
