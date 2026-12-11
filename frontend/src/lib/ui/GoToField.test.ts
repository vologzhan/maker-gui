import { describe, expect, it } from 'vitest'
import { createRawSnippet } from 'svelte'
import { render } from 'svelte/server'
import GoToField, { type GoTarget } from './GoToField.svelte'

const children = createRawSnippet(() => ({ render: () => '<input type="text">' }))

function html(target: GoTarget): string {
  return render(GoToField, { props: { target, children } }).body
}

describe('GoToField', () => {
  it('поле, за ним активная кнопка с подписью цели', () => {
    const body = html({ label: 'Перейти к таблице', go: () => {} })
    expect(body.indexOf('<input')).toBeLessThan(body.indexOf('<button'))
    expect(body).toContain('aria-label="Перейти к таблице"')
    expect(body).not.toMatch(/<button[^>]*disabled/)
  })

  it('цели нет — кнопка видна, неактивна, подсказка — причина', () => {
    expect(html({ reason: 'Таблица не выбрана' })).toMatch(/<button[^>]*disabled[^>]*title="Таблица не выбрана"/)
  })
})
