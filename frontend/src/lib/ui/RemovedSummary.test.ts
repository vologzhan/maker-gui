import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import RemovedSummary from './RemovedSummary.svelte'

describe('RemovedSummary', () => {
  it('без состава — только фраза, кнопки имён нет', () => {
    const html = render(RemovedSummary, { props: { phrase: 'The service will be deleted.' } }).body
    expect(html).toContain('The service will be deleted.')
    expect(html).not.toContain('aria-expanded')
  })

  it('с составом — имена свёрнуты, кнопка Show names с aria-expanded=false', () => {
    const html = render(RemovedSummary, {
      props: { phrase: 'This will also delete: 1 endpoint.', parts: [{ kind: 'endpoint', names: ['list'] }] },
    }).body
    expect(html).toContain('Show names')
    expect(html).toContain('aria-expanded="false"')
    expect(html).not.toContain('>list<')
  })
})
