import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ComposeActions from './ComposeActions.svelte'

describe('блок контейнеров: строка кнопок (TASK 8, 13; FAQ 6, 7)', () => {
  it('три кнопки в порядке up -d, down, «↻ Обновить»', () => {
    const html = render(ComposeActions, { props: { busy: false, onup: () => {}, ondown: () => {}, onreload: () => {} } }).body
    const up = html.indexOf('docker compose up -d')
    const down = html.indexOf('docker compose down')
    const reload = html.indexOf('↻ Обновить')
    expect(up).toBeGreaterThan(-1)
    expect(down).toBeGreaterThan(up)
    expect(reload).toBeGreaterThan(down)
    expect(html.match(/<button/g)).toHaveLength(3)
    expect(html).not.toContain('disabled')
  })

  it('при busy все три кнопки disabled', () => {
    const html = render(ComposeActions, { props: { busy: true, onup: () => {}, ondown: () => {}, onreload: () => {} } }).body
    expect(html.match(/<button[^>]*disabled/g)).toHaveLength(3)
  })
})
