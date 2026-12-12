import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Modal from './Modal.svelte'

const base = { title: 'Новое', confirmLabel: 'Create', onconfirm: () => {}, oncancel: () => {} }

describe('Modal', () => {
  it('ошибка показывается внутри окна с role=alert, без ошибки — нет', () => {
    const html = render(Modal, { props: { ...base, error: 'name taken' } }).body
    expect(html.indexOf('role="dialog"')).toBeLessThan(html.indexOf('name taken'))
    expect(html).toMatch(/<[^>]*role="alert"[^>]*>name taken</)

    expect(render(Modal, { props: { ...base, error: '' } }).body).not.toContain('role="alert"')
    expect(render(Modal, { props: base }).body).not.toContain('role="alert"')
  })

  it('основная кнопка неактивна, пока не ready; по умолчанию активна', () => {
    const notReady = render(Modal, { props: { ...base, ready: false } }).body
    expect(notReady).toMatch(/<button class="primary[^"]*" disabled[^>]*>Create</)

    const ready = render(Modal, { props: base }).body
    expect(ready).toMatch(/<button class="primary[^"]*"[^>]*>Create</)
    expect(ready).not.toMatch(/disabled/)
  })

  it('вид danger — класс danger у основной кнопки', () => {
    const html = render(Modal, { props: { ...base, confirmVariant: 'danger', confirmLabel: 'Delete' } }).body
    expect(html).toMatch(/<button class="danger[^"]*"[^>]*>Delete</)
  })
})

describe('Modal: ширина и занятость', () => {
  it('широкий вариант получает класс wide, обычный — нет', () => {
    expect(render(Modal, { props: { ...base, wide: true } }).body).toMatch(/class="[^"]*\bdialog\b[^"]*\bwide\b/)
    expect(render(Modal, { props: base }).body).not.toMatch(/class="[^"]*\bdialog\b[^"]*\bwide\b/)
  })

  it('busy: кнопки отмены и подтверждения неактивны', () => {
    const html = render(Modal, { props: { ...base, busy: true } }).body
    expect(html).toMatch(/<button[^>]*disabled[^>]*>Cancel</)
    expect(html).toMatch(/<button class="primary[^"]*" disabled[^>]*>Create</)
  })
})
