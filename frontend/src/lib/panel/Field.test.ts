import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Field from './Field.svelte'

const noop = () => Promise.resolve()

describe('Field: ошибка поля из дерева (№4, шаг 7б)', () => {
  it('сообщение ошибки под полем — с подписью и без неё', () => {
    const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')
    const BELOW = /<input[^>]*>\s*<span class="message[^"]*" role="alert">not filled<\/span>/
    const labeled = strip(render(Field, { props: { label: 'Path', value: '', message: 'required', onsave: noop } }).body)
    expect(labeled).toMatch(/<span class="title[^"]*">Path<\/span>/)
    expect(labeled).toMatch(BELOW)
    expect(strip(render(Field, { props: { label: 'Path', value: '', message: 'required', hideLabel: true, onsave: noop } }).body)).toMatch(BELOW)
  })

  it('без сообщения подсказки нет', () => {
    const html = render(Field, { props: { label: 'Path', value: '', onsave: noop } }).body
    expect(html).not.toContain('not filled')
  })
})

describe('Field: предупреждение warning', () => {
  it('жёлтая рамка и текст под полем; при ошибке — только ошибка', () => {
    const props = { label: 'Name', value: '', warning: 'change me', onsave: noop }
    const html = render(Field, { props }).body
    expect(html).toMatch(/<div class="field[^"]*\bwarned\b/)
    expect(html).toContain('change me')
    const failed = render(Field, { props: { ...props, message: 'required' } }).body
    expect(failed).toContain('not filled')
    expect(failed).not.toContain('change me')
    expect(failed).not.toMatch(/\bwarned\b/)
  })
})

describe('Field: фокус только по щелчку в само поле', () => {
  it('обёртка поля — не label, поле подписано через aria-label', () => {
    const html = render(Field, { props: { label: 'Path', value: '/x', onsave: noop } }).body
    expect(html).not.toContain('<label')
    expect(html).toContain('aria-label="Path"')
  })
})

describe('Field: «Review changes» под ошибкой с confirm (шаг 7)', () => {
  it('ошибка и переданное действие — кнопка под сообщением', () => {
    const html = render(Field, { props: { label: 'Path', value: '', message: 'Other services use it', review: true, onsave: noop } }).body
    expect(html.indexOf('Other services use it')).toBeLessThan(html.indexOf('Review changes'))
    expect(html).toMatch(/<button[^>]*>Review changes<\/button>/)
  })

  it('без ошибки кнопки нет даже с действием', () => {
    const html = render(Field, { props: { label: 'Path', value: '', review: true, onsave: noop } }).body
    expect(html).not.toContain('Review changes')
  })

  it('ошибка без действия — кнопки нет', () => {
    const html = render(Field, { props: { label: 'Path', value: '', message: 'required', onsave: noop } }).body
    expect(html).not.toContain('Review changes')
  })
})
