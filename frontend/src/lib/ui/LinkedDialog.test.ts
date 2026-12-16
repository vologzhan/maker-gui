import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import LinkedDialog from './LinkedDialog.svelte'
import type { LinkView } from './ChoiceList.svelte'

const link: LinkView = { id: 'c1', text: 'comment.post_id', cells: [{ caption: 'Table', value: 'comment' }, { caption: 'Column', value: 'post_id' }], marks: [], kind: 'column', actions: ['unlink', 'delete'], default: 'unlink', causes: ['root'], owner: null }

const props = { title: 'Delete table "post"?', text: 'This will also delete:', confirmLabel: 'Delete', onconfirm: () => {}, oncancel: () => {}, onchoices: () => {} }

describe('LinkedDialog', () => {
  it('со списком — широкое окно, строки внутри', () => {
    const html = render(LinkedDialog, { props: { ...props, links: [link], choices: {} } }).body
    expect(html).toMatch(/class="dialog[^"]*\bwide\b/)
    expect(html).toContain('aria-label="Table: comment, Column: post_id"')
    expect(html).toContain('This will also delete:')
  })

  it('каждое предупреждение — своей строкой', () => {
    const html = render(LinkedDialog, { props: { ...props, warning: 'one\ntwo', links: [link], choices: {} } }).body
    expect(html.match(/class="message/g)).toHaveLength(2)
  })

  it('без списка — обычная ширина, строк нет', () => {
    const html = render(LinkedDialog, { props: { ...props, links: [], choices: {} } }).body
    expect(html).not.toMatch(/class="dialog[^"]*\bwide\b/)
    expect(html).not.toContain('radiogroup')
  })

  it('с требованием имени — поле подтверждения после списка', () => {
    const html = render(LinkedDialog, { props: { ...props, title: 'Delete service "shop"?', requireName: 'shop', links: [link], choices: {} } }).body
    expect(html).toContain('Type &quot;shop&quot; to confirm')
    expect(html.indexOf('radiogroup')).toBeLessThan(html.indexOf('to confirm'))
  })

  it('предупреждения по группам: заголовок блока; endpoint в обеих группах выводится дважды', () => {
    const notes = [
      { key: 'emptied:0', group: 'emptied' as const, text: 'user / get', causes: ['dto'] },
      { key: 'manual:0', group: 'manual' as const, text: 'user / get', causes: ['dto'] },
    ]
    const html = render(LinkedDialog, { props: { ...props, notes, links: [], choices: {} } }).body
    expect(html).toContain('Request or Response will become empty')
    expect(html).toContain('Hand-written code to check')
    expect(html.match(/user \/ get/g)).toHaveLength(2)
  })

  it('внешние изменения — отдельным блоком, даже без строк окна', () => {
    const notes = [{ key: 'external:0', group: 'external' as const, text: 'Service: billing, shop client', causes: ['ep'] }]
    const html = render(LinkedDialog, { props: { ...props, notes, links: [], choices: {} } }).body
    expect(html).toContain('Other services will change')
    expect(html).toContain('Service: billing, shop client')
  })
})
