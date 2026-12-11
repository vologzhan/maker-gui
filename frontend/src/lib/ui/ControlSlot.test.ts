import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import ControlRow from './ControlRow.svelte'
import ControlSlot from './ControlSlot.svelte'

const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')
const children = createRawSnippet(() => ({ render: () => '<button>x</button>' }))

describe('ControlRow и ControlSlot: поле не сдвигается от подписи под ним', () => {
  it('строка — по верху, у слота строка высотой с поле', () => {
    expect(strip(render(ControlRow, { props: { children } }).body)).toMatch(/<div class="control-row small[^"]*">\s*<button>x<\/button>/)
    expect(strip(render(ControlSlot, { props: { children } }).body)).toMatch(/<span class="control-slot[^"]*">\s*<span class="control-line[^"]*"><button>x<\/button><\/span>/)
  })

  it('labeled — пустая строка подписи над слотом, чтобы кнопка встала на уровень поля с подписью', () => {
    const html = strip(render(ControlSlot, { props: { labeled: true, children } }).body)
    expect(html).toMatch(/<span class="label-line[^"]*" aria-hidden="true">\u00a0<\/span>\s*<span class="control-line/)
  })
})
