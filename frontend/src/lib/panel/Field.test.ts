import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Field from './Field.svelte'

const noop = () => Promise.resolve()

describe('Field: предупреждение warning', () => {
  it('жёлтая рамка (warned, не invalid) и текст под полем, без подсказки при наведении; без warning — нет', () => {
    const html = render(Field, { props: { label: 'Name', value: '', warning: 'Задайте своё имя', onsave: noop } }).body
    expect(html).toMatch(/<div class="field[^"]*\bwarned\b/)
    expect(html).not.toMatch(/\binvalid\b/)
    expect(html.replace(/<!--[\s\S]*?-->/g, '')).toMatch(/<input[^>]*>\s*<span class="message[^"]*\bwarning\b[^"]*">Задайте своё имя<\/span>/)
    expect(html).not.toContain('title=')
    const plain = render(Field, { props: { label: 'Name', value: '', onsave: noop } }).body
    expect(plain).not.toMatch(/\bwarned\b/)
    expect(plain).not.toContain('title=')
  })
})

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
