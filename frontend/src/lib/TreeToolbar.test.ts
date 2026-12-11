import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Tree from './Tree.svelte'

describe('Tree: панель над деревом (TASK 2, FAQ 2, 13)', () => {
  it('кнопка «Сервис» с видимым текстом и подписью «Добавить сервис», текстовая кнопка «↻ Перечитать с диска»', () => {
    const html = render(Tree).body
    expect(html).toContain('>Service<')
    expect(html).toContain('aria-label="Add service"')
    expect(html).toContain('↻ Reload from disk')
  })

  it('кнопка «+ Сервис» без текста «+ » в подписи', () => {
    const html = render(Tree).body
    expect(html).not.toContain('+ Service')
  })
})
