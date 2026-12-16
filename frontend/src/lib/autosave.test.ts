import { describe, expect, it, vi } from 'vitest'
import { HttpError } from '../api/http'
import { Cancelled, adoptIncoming, autosave, commitPolicy, resend, saveReported } from './autosave'

describe('autosave', () => {
  it('отмена окна возвращает прежнее значение без ошибки и без сообщения', async () => {
    const onOtherError = vi.fn()
    const out = await autosave('a', 'b', async () => { throw new Cancelled() }, onOtherError)
    expect(out).toEqual({ saved: 'a', error: null, cancelled: true })
    expect(onOtherError).not.toHaveBeenCalled()
  })

  it('значение без изменений не отправляется', async () => {
    const send = vi.fn(async () => {})
    const out = await autosave('a', 'a', send, vi.fn())
    expect(send).not.toHaveBeenCalled()
    expect(out).toEqual({ saved: 'a', error: null })
  })

  it('пустое значение отправляется, сервер решает (№26, шаг 7)', async () => {
    const send = vi.fn(async () => {
      throw new HttpError('required', 400, [{ name: 'name', message: 'required' }])
    })
    const out = await autosave('a', '', send, vi.fn())
    expect(send).toHaveBeenCalledWith('')
    expect(out).toEqual({ saved: 'a', error: 'required' })
  })

  it('обязательное поле: непустое значение отправляется как обычно', async () => {
    const send = vi.fn(async () => {})
    const out = await autosave('a', 'b', send, vi.fn())
    expect(send).toHaveBeenCalledWith('b')
    expect(out).toEqual({ saved: 'b', error: null })
  })

  it('успешное изменение становится сохранённым значением', async () => {
    const send = vi.fn(async () => {})
    const out = await autosave('a', 'b', send, vi.fn())
    expect(send).toHaveBeenCalledWith('b')
    expect(out).toEqual({ saved: 'b', error: null })
  })

  it('ошибка 400 привязывается к изменённому полю: значение не сохраняется, текст ошибки возвращается', async () => {
    const send = vi.fn(async () => {
      throw new HttpError('type: пусто', 400)
    })
    const onOther = vi.fn()
    const out = await autosave('a', 'b', send, onOther)
    expect(out).toEqual({ saved: 'a', error: 'type: пусто' })
    expect(onOther).not.toHaveBeenCalled()
  })

  it('прочие ошибки (например 409) передаются наружу, поле не помечается', async () => {
    const failure = new HttpError('файл изменён', 409)
    const onOther = vi.fn()
    const out = await autosave('a', 'b', async () => {
      throw failure
    }, onOther)
    expect(onOther).toHaveBeenCalledWith(failure)
    expect(out).toEqual({ saved: 'a', error: null })
  })
})

describe('commitPolicy', () => {
  it('текст сохраняется по blur или Enter', () => {
    expect(commitPolicy('text')).toBe('blur')
  })

  it('select и checkbox сохраняются сразу при изменении', () => {
    expect(commitPolicy('select')).toBe('change')
    expect(commitPolicy('checkbox')).toBe('change')
  })
})

describe('adoptIncoming', () => {
  it('значение из перечитанного дерева (после 409) заменяет сохранённое', () => {
    expect(adoptIncoming('old', 'new')).toEqual({ value: 'new' })
  })

  it('совпадающее значение ничего не меняет', () => {
    expect(adoptIncoming('same', 'same')).toBeNull()
  })
})

describe('saveReported: один путь для записи и «Review changes» (замечания 2, 3)', () => {
  it('успех — ok без ошибки', async () => {
    expect(await saveReported(async () => {}, vi.fn())).toEqual({ ok: true, error: null })
  })

  it('отмена окна — не ok, без ошибки и без отчёта', async () => {
    const onOther = vi.fn()
    expect(await saveReported(async () => { throw new Cancelled() }, onOther)).toEqual({ ok: false, error: null, cancelled: true })
    expect(onOther).not.toHaveBeenCalled()
  })

  it('409 при повторе передаётся наружу для показа и перечитывания дерева', async () => {
    const failure = new HttpError('файл изменён', 409)
    const onOther = vi.fn()
    expect(await saveReported(async () => { throw failure }, onOther)).toEqual({ ok: false, error: null })
    expect(onOther).toHaveBeenCalledWith(failure)
  })

  it('400 возвращается текстом под полем', async () => {
    expect(await saveReported(async () => { throw new HttpError('имя: пусто', 400) }, vi.fn())).toEqual({ ok: false, error: 'имя: пусто' })
  })
})

describe('resend: «Review changes» повторяет запись даже без изменения значения (замечание 3)', () => {
  it('значение совпадает с сохранённым — всё равно уходит в send', async () => {
    const send = vi.fn(async () => {})
    const out = await resend('a', 'a', send, vi.fn())
    expect(send).toHaveBeenCalledWith('a')
    expect(out).toEqual({ saved: 'a', error: null })
  })
})
