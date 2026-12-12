import { describe, expect, it, vi } from 'vitest'
import { HttpError } from '../api/http'
import { Cancelled, adoptIncoming, autosave, commitPolicy } from './autosave'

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
