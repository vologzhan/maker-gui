import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import LinkedDialog from './LinkedDialog.svelte'
import type { LinkView } from './ChoiceList.svelte'

const link: LinkView = { id: 'c1', text: 'comment.post_id', label: 'comment.post_id', marks: [], kind: 'column', actions: ['unlink', 'delete'], default: 'unlink', causes: ['root'], owner: null }

const props = { title: 'Delete table "post"?', text: 'The table and its 1 column will be deleted.', confirmLabel: 'Delete', onconfirm: () => {}, oncancel: () => {}, onchoices: () => {} }

describe('LinkedDialog', () => {
  it('со списком — широкое окно, строки внутри', () => {
    const html = render(LinkedDialog, { props: { ...props, links: [link], choices: {} } }).body
    expect(html).toMatch(/class="dialog[^"]*\bwide\b/)
    expect(html).toContain('aria-label="comment.post_id"')
    expect(html).toContain('The table and its 1 column will be deleted.')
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

  it('пояснение про Unlink — под списком, только пока выбран Unlink', () => {
    const unlink = render(LinkedDialog, { props: { ...props, links: [link], choices: {} } }).body
    expect(unlink).toContain('Unlink keeps the column and its data.')
    const del = render(LinkedDialog, { props: { ...props, links: [link], choices: { c1: 'delete' } } }).body
    expect(del).not.toContain('Unlink keeps the column and its data.')
  })

  it('Unlink связки — пояснение, что таблица больше не many-to-many', () => {
    const table: LinkView = { ...link, id: 't1', text: 'post_tag', label: 'post_tag', kind: 'table' }
    const html = render(LinkedDialog, { props: { ...props, links: [table], choices: { t1: 'unlink' } } }).body
    expect(html).toContain('it is no longer many-to-many')
    expect(html).not.toContain('Unlink keeps the column and its data.')
  })
})
