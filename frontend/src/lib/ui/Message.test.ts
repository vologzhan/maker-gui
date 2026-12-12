import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Message from './Message.svelte'

describe('Message: единый вывод ошибок', () => {
  it('по умолчанию — ошибка: красная, role="alert"', () => {
    expect(render(Message, { props: { text: 'not filled' } }).body).toMatch(/<span class="message[^"]*" role="alert">not filled<\/span>/)
  })

  it('жёлтое предупреждение только явным warning, без alert', () => {
    const html = render(Message, { props: { text: 'change me', warning: true } }).body
    expect(html).toMatch(/<span class="message[^"]*\bwarning\b[^"]*">change me<\/span>/)
    expect(html).not.toContain('role=')
  })

  it('hint — приглушённая подсказка без alert', () => {
    const html = render(Message, { props: { text: 'Unlink keeps the column.', hint: true } }).body
    expect(html).toMatch(/<span class="message hint[^"]*">Unlink keeps the column\.<\/span>/)
    expect(html).not.toContain('role=')
  })

  it('pre — для многострочного вывода команд', () => {
    expect(render(Message, { props: { text: 'a\nb', pre: true } }).body).toMatch(/<pre class="message[^"]*" role="alert">a\nb<\/pre>/)
  })
})
