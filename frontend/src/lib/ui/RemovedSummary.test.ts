import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import RemovedSummary from './RemovedSummary.svelte'

describe('RemovedSummary', () => {
  it('без состава — только фраза, кнопки имён нет', () => {
    const html = render(RemovedSummary, { props: { phrase: 'The service will be deleted.' } }).body
    expect(html).toContain('The service will be deleted.')
    expect(html).not.toContain('aria-expanded')
  })

  it('с составом — каждый вид своей строкой со своей кнопкой Show, имена свёрнуты', () => {
    const html = render(RemovedSummary, {
      props: { phrase: 'This will also delete:', parts: [{ kind: 'controller', names: ['item', 'tag'] }, { kind: 'endpoint', names: ['list'] }] },
    }).body
    expect(html).toContain('2 controllers')
    expect(html).toContain('1 endpoint')
    expect(html).toContain('aria-label="Show controllers"')
    expect(html).toContain('aria-label="Show endpoints"')
    expect(html.match(/aria-expanded="false"/g)).toHaveLength(2)
    expect(html).not.toContain('>list<')
  })
})
