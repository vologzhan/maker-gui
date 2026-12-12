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

describe('Field: фокус только по щелчку в само поле', () => {
  it('обёртка поля — не label, поле подписано через aria-label', () => {
    const html = render(Field, { props: { label: 'Path', value: '/x', onsave: noop } }).body
    expect(html).not.toContain('<label')
    expect(html).toContain('aria-label="Path"')
  })
})
