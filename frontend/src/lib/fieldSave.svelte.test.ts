import { describe, expect, it, vi } from 'vitest'
import { HttpError } from '../api/http'
import { Cancelled } from './autosave'
import { FieldSave } from './fieldSave.svelte'

const cancelled = async () => { throw new Cancelled() }

function field(onsave: (value: string) => Promise<unknown>, extra = {}) {
  return new FieldSave<string>('card', () => ({ onsave, ...extra }))
}

describe('FieldSave: «Review changes» отправляет показанное значение (раунд 2, №14)', () => {
  it('после Cancel — значение, которое вернулось в поле, а не отменённое', async () => {
    const onsave = vi.fn(cancelled)
    const f = field(onsave)
    await f.save('profile')
    expect(onsave).toHaveBeenLastCalledWith('profile')
    expect(f.shown).toBe('card')
    await f.review()
    expect(onsave).toHaveBeenCalledTimes(2)
    expect(onsave).toHaveBeenLastCalledWith('card')
  })

  it('после отказа в confirm — прежнее значение', async () => {
    const onsave = vi.fn(async () => {})
    const f = field(onsave, { confirm: async () => false })
    await f.save('profile')
    expect(onsave).not.toHaveBeenCalled()
    await f.review()
    expect(onsave).toHaveBeenCalledExactlyOnceWith('card')
  })

  it('после ошибки 400 — значение с ошибкой: оно осталось в поле', async () => {
    const onsave = vi.fn(async () => { throw new HttpError('name is taken', 400) })
    const f = field(onsave)
    await f.save('profile')
    expect(f.shown).toBe('profile')
    expect(f.error).toBe('name is taken')
    await f.review()
    expect(onsave).toHaveBeenCalledTimes(2)
    expect(onsave).toHaveBeenLastCalledWith('profile')
  })

  it('после успешной записи — записанное значение', async () => {
    const onsave = vi.fn(async () => {})
    const f = field(onsave)
    await f.save('profile')
    await f.review()
    expect(onsave.mock.calls).toEqual([['profile'], ['profile']])
  })

  it('пока идёт запись, второй не запускает', async () => {
    let finish = () => {}
    const onsave = vi.fn(() => new Promise<void>((resolve) => { finish = resolve }))
    const f = field(onsave)
    const saving = f.save('profile')
    expect(f.busy).toBe(true)
    await f.review()
    expect(onsave).toHaveBeenCalledExactlyOnceWith('profile')
    finish()
    await saving
    expect(f.busy).toBe(false)
  })
})

describe('FieldSave: запись и значение из дерева', () => {
  it('без изменений не отправляет, ошибка проверки — текст без отправки', async () => {
    const onsave = vi.fn(async () => {})
    const f = field(onsave, { check: (text: string) => (text === 'bad' ? 'not a number' : null) })
    await f.save('card')
    await f.save('bad')
    expect(f.error).toBe('not a number')
    expect(f.shown).toBe('bad')
    expect(onsave).not.toHaveBeenCalled()
  })

  it('новое значение дерева заменяет показанное и ошибку, прежнее — нет', async () => {
    const f = field(async () => { throw new HttpError('name is taken', 400) })
    await f.save('profile')
    f.adopt('card')
    expect(f.shown).toBe('profile')
    f.adopt('tag')
    expect(f.shown).toBe('tag')
    expect(f.error).toBeNull()
  })
})
