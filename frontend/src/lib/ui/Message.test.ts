import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Message from './Message.svelte'

describe('Message: единый вывод ошибок и подсказок', () => {
  it('ошибка — красная, с role="alert"; подсказка warn — без alert', () => {
    expect(render(Message, { props: { text: 'bad' } }).body).toMatch(/<span class="message error[^"]*" role="alert">bad<\/span>/)
    const warn = render(Message, { props: { text: 'not filled', tone: 'warn' } }).body
    expect(warn).toMatch(/<span class="message warn[^"]*">not filled<\/span>/)
    expect(warn).not.toContain('role=')
  })

  it('pre — для многострочного вывода команд', () => {
    expect(render(Message, { props: { text: 'a\nb', pre: true } }).body).toMatch(/<pre class="message error[^"]*" role="alert">a\nb<\/pre>/)
  })
})
