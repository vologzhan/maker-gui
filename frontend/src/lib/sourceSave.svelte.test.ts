import { describe, expect, it, vi } from 'vitest'
import { HttpError } from '../api/http'
import { Cancelled } from './autosave'
import { NO_SOURCES } from './fieldType'
import { SourceSave, type SourceChange } from './sourceSave.svelte'

const sources = { ...NO_SOURCES, from_path: true }

function checks(onsave: (change: SourceChange) => Promise<unknown>) {
  return new SourceSave(sources, () => ({ sources, onsave }))
}

describe('SourceSave: «Review changes» отправляет показанные галочки (раунд 2, №14)', () => {
  it.each([
    ['Cancel', () => new Cancelled(), null],
    ['ошибки 400', () => new HttpError('not allowed', 400), 'not allowed'],
  ])('после %s галочка возвращается и больше не уходит', async (_, failure, error) => {
    const onsave = vi.fn(async (_: SourceChange) => { throw failure() })
    const s = checks(onsave)
    await s.toggle('from_body', true)
    expect(onsave).toHaveBeenLastCalledWith({ from_body: true })
    expect(s.shown).toEqual(sources)
    expect(s.error).toBe(error)
    await s.review()
    expect(onsave).toHaveBeenCalledTimes(2)
    expect({ ...sources, ...onsave.mock.lastCall?.[0] }).toEqual(sources)
  })

  it('галочка показана сразу, до ответа; второй записи кнопка не запускает', async () => {
    let finish = () => {}
    const onsave = vi.fn(() => new Promise<void>((resolve) => { finish = resolve }))
    const s = checks(onsave)
    const saving = s.toggle('from_body', true)
    expect(s.shown).toEqual({ ...sources, from_body: true })
    await s.review()
    expect(onsave).toHaveBeenCalledTimes(1)
    finish()
    await saving
    expect(s.shown.from_body).toBe(true)
    void s.review()
    expect(onsave).toHaveBeenCalledTimes(2)
  })

  it('имя заголовка: запись занимает кнопку, ошибка уходит в поле', async () => {
    let fail = (_: unknown) => {}
    const onsave = vi.fn((_: SourceChange) => new Promise<void>((_, reject) => { fail = reject }))
    const s = checks(onsave)
    const saving = s.saveHeader('User-Id')
    expect(onsave).toHaveBeenCalledWith({ header: 'User-Id' })
    await s.review()
    expect(onsave).toHaveBeenCalledTimes(1)
    fail(new Cancelled())
    await expect(saving).rejects.toBeInstanceOf(Cancelled)
    void s.review()
    expect(onsave).toHaveBeenCalledTimes(2)
  })
})
