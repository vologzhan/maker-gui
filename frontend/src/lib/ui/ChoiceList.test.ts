import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ChoiceList, { type LinkView } from './ChoiceList.svelte'

const base = { causes: ['root'], owner: null, default: 'unlink' }
const links: LinkView[] = [
  { ...base, id: 'c1', text: 'comment.post_id', cells: [{ caption: 'Table', value: 'comment' }, { caption: 'Column', value: 'post_id' }], marks: [], kind: 'column', actions: ['unlink', 'delete'] },
  { ...base, id: 't1', text: 'post_tag', cells: [{ caption: 'Table', value: 'post_tag' }], marks: ['m2m'], kind: 'table', actions: ['unlink', 'delete'] },
]

function inputs(html: string): string[] {
  return html.match(/<input[^>]*>/g) ?? []
}

describe('ChoiceList', () => {
  it('две строки: две группы radio с подписями, выбран вариант по умолчанию, All у каждого действия', () => {
    const html = render(ChoiceList, { props: { links, choices: {}, onchange: () => {} } }).body
    expect(html.match(/role="radiogroup"/g)).toHaveLength(2)
    expect(html).toContain('aria-label="Table: comment, Column: post_id"')
    expect(html).toContain('post_tag')
    expect(html).toContain('aria-label="Keep all"')
    expect(html).toContain('aria-label="Delete all"')
    const unlink = inputs(html).filter((i) => i.includes('aria-label="Keep"'))
    expect(unlink).toHaveLength(2)
    expect(unlink.every((i) => i.includes('checked'))).toBe(true)
    const deleteColumn = inputs(html).find((i) => i.includes('aria-label="Delete column"'))
    expect(deleteColumn).toBeDefined()
    expect(deleteColumn).not.toContain('checked')
  })

  it('полное имя таблицы и колонки — во всплывающей подсказке своей ячейки', () => {
    const html = render(ChoiceList, { props: { links, choices: {}, onchange: () => {} } }).body
    expect(html).toContain('title="comment"')
    expect(html).toContain('title="post_id"')
  })

  it('Keep — переименование зачёркнуто, имя таблицы строки-колонки — нет', () => {
    const rename = links.map((l) => ({ ...l, actions: ['rename', 'keep'], default: 'rename' }))
    const kept = (choices: Record<string, string>) =>
      render(ChoiceList, { props: { links: rename, choices, onchange: () => {} } }).body.match(/class="value[^"]*\bkept\b[^"]*" title="[^"]*"/g) ?? []
    expect(kept({})).toEqual([])
    expect(kept({ c1: 'keep' })).toEqual([expect.stringContaining('title="post_id"')])
    expect(kept({ c1: 'keep', t1: 'keep' })).toHaveLength(2)
  })

  it('вложенная строка называет родителя в aria-label, корневая — нет', () => {
    const nested = [links[1], { ...links[0], id: 'n', text: 'log.post_tag_id', cells: [{ caption: 'Table', value: 'log' }, { caption: 'Column', value: 'post_tag_id → article_tag_id' }], causes: ['t1'] }]
    const html = render(ChoiceList, { props: { links: nested, choices: { t1: 'delete' }, onchange: () => {} } }).body
    expect(html).toContain('aria-label="Table: log, Column: post_tag_id → article_tag_id, linked to post_tag"')
    expect(html).toContain('aria-label="Table: post_tag"')
  })

  it('недоступное действие — неактивный radio', () => {
    const mixed = [{ ...links[0], actions: ['unlink'] }, links[1]]
    const html = render(ChoiceList, { props: { links: mixed, choices: {}, onchange: () => {} } }).body
    const deleteColumn = inputs(html).find((i) => i.includes('aria-label="Delete column"'))
    expect(deleteColumn).toContain('disabled')
    const deleteTable = inputs(html).find((i) => i.includes('aria-label="Delete table"'))
    expect(deleteTable).not.toContain('disabled')
  })

  it('список пуст — ни шапки, ни кнопок All', () => {
    const html = render(ChoiceList, { props: { links: [], choices: {}, onchange: () => {} } }).body
    expect(html).not.toContain('radiogroup')
    expect(html).not.toContain('all"')
    expect(html).not.toContain('>All<')
  })
})
