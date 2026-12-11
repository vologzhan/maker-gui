import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Tree from './Tree.svelte'

describe('Tree: без панели кнопок над деревом', () => {
  it('нет кнопок «+ Сервис» и «↻ Перечитать с диска»', () => {
    const html = render(Tree).body
    expect(html).not.toContain('aria-label="Add service"')
    expect(html).not.toContain('Reload from disk')
  })
})
