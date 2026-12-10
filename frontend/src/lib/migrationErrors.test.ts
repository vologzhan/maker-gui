import { afterEach, describe, expect, it, vi } from 'vitest'

/** localStorage в памяти: в vitest без DOM его нет. */
function memoryStorage(initial: Record<string, string> = {}) {
  const items = new Map(Object.entries(initial))
  return {
    getItem: (k: string) => items.get(k) ?? null,
    setItem: (k: string, v: string) => void items.set(k, v),
    items,
  }
}

const KEY = 'maker-gui:migration-errors'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('migrationErrors: ошибка миграции переживает перезагрузку страницы', () => {
  it('при загрузке модуля читается из localStorage', async () => {
    vi.stubGlobal('localStorage', memoryStorage({ [KEY]: JSON.stringify({ shop: 'boom' }) }))
    const { migrationErrors } = await import('./migrationErrors.svelte')
    expect(migrationErrors.shop).toBe('boom')
  })

  it('setMigrationError записывает и сбрасывает в localStorage', async () => {
    const storage = memoryStorage()
    vi.stubGlobal('localStorage', storage)
    const { migrationErrors, setMigrationError } = await import('./migrationErrors.svelte')
    setMigrationError('shop', 'boom')
    expect(JSON.parse(storage.items.get(KEY)!)).toEqual({ shop: 'boom' })
    setMigrationError('shop', null)
    expect(migrationErrors.shop).toBeUndefined()
    expect(JSON.parse(storage.items.get(KEY)!)).toEqual({})
  })

  it('битое значение в хранилище — пусто, без исключения', async () => {
    vi.stubGlobal('localStorage', memoryStorage({ [KEY]: '{' }))
    const { migrationErrors } = await import('./migrationErrors.svelte')
    expect(migrationErrors).toEqual({})
  })
})
