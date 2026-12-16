import { describe, expect, it } from 'vitest'
import { applyAll, carryChoices, columnsOf, relevantNotes, requestBody, setChoice, shownRows, summary, type LinkRow } from './linkedRows'

const row = (over: Partial<LinkRow> & { id: string; text: string }): LinkRow => ({
  kind: 'table',
  actions: ['unlink', 'delete'],
  default: 'unlink',
  causes: ['post'],
  owner: null,
  ...over,
})

const postDelete = [
  row({ id: 'post_tag', text: 'post_tag' }),
  row({ id: 'log', text: 'log', causes: ['post_tag'] }),
]

describe('shownRows: видимые строки и глубина', () => {
  it('корневая строка видна, вложенная — только когда её связка удаляется', () => {
    expect(shownRows(postDelete, {}).map((s) => [s.row.id, s.depth])).toEqual([['post_tag', 0]])
    expect(shownRows(postDelete, { post_tag: 'delete' }).map((s) => [s.row.id, s.depth])).toEqual([
      ['post_tag', 0],
      ['log', 1],
    ])
  })

  it('Unlink у связки убирает log, возврат на Delete восстанавливает её прежний выбор', () => {
    let choices = setChoice({ post_tag: 'delete' }, 'log', 'delete')
    choices = setChoice(choices, 'post_tag', 'unlink')
    expect(shownRows(postDelete, choices).map((s) => s.row.id)).toEqual(['post_tag'])
    choices = setChoice(choices, 'post_tag', 'delete')
    expect(shownRows(postDelete, choices).map((s) => s.row.id)).toEqual(['post_tag', 'log'])
    expect(choices.log).toBe('delete')
  })

  it('строка показывается один раз, под первой сработавшей причиной', () => {
    const links = [
      row({ id: 'a', text: 'a' }),
      row({ id: 'b', text: 'b' }),
      row({ id: 'c', text: 'c', causes: ['a', 'b'] }),
    ]
    const shown = shownRows(links, { a: 'delete', b: 'delete' })
    expect(shown.map((s) => [s.row.id, s.depth])).toEqual([
      ['a', 0],
      ['c', 1],
      ['b', 0],
    ])
  })

  it('колонка с owner скрыта, когда её таблица удаляется, и видна под ним при Unlink', () => {
    const links = [
      row({ id: 'tag', text: 'tag' }),
      row({ id: 'tag.post_id', text: 'tag.post_id', kind: 'column', actions: ['unlink', 'delete'], default: 'unlink', causes: ['post'], owner: 'tag' }),
    ]
    expect(shownRows(links, {}).map((s) => [s.row.id, s.depth])).toEqual([
      ['tag', 0],
      ['tag.post_id', 1],
    ])
    expect(shownRows(links, { tag: 'delete' }).map((s) => s.row.id)).toEqual(['tag'])
  })
})

describe('applyAll: All ставит действие везде, где оно доступно', () => {
  it('включая скрытые строки', () => {
    expect(applyAll(postDelete, {}, 'delete')).toEqual({ post_tag: 'delete', log: 'delete' })
  })

  it('действие недоступно в строке — строка не меняется', () => {
    const links = [row({ id: 'pk', text: 'pk', kind: 'column', actions: ['unlink'] })]
    expect(applyAll(links, { pk: 'unlink' }, 'delete')).toEqual({ pk: 'unlink' })
  })
})

describe('requestBody и carryChoices', () => {
  it('тело запроса — только видимые строки с действием по умолчанию', () => {
    const choices = { log: 'delete' }
    expect(requestBody(postDelete, choices)).toEqual([{ id: 'post_tag', action: 'unlink' }])
    expect(requestBody(postDelete, { ...choices, post_tag: 'delete' })).toEqual([
      { id: 'post_tag', action: 'delete' },
      { id: 'log', action: 'delete' },
    ])
  })

  it('в новом списке выбор сохраняется у строк с тем же id, если действие доступно', () => {
    const next = [row({ id: 'post_tag', text: 'post_tag' }), row({ id: 'x', text: 'x', kind: 'column', actions: ['unlink'] })]
    expect(carryChoices(next, { post_tag: 'delete', x: 'delete', gone: 'delete' })).toEqual({ post_tag: 'delete' })
  })
})

describe('summary: итог для скринридера', () => {
  it('считает видимые строки по действиям', () => {
    const links = [
      row({ id: 'a', text: 'a' }),
      row({ id: 'b', text: 'b', causes: ['a'] }),
      row({ id: 'c', text: 'c', causes: ['a'] }),
      row({ id: 'd', text: 'd', causes: ['a'] }),
      row({ id: 'e', text: 'e', causes: ['a'] }),
    ]
    const choices = { a: 'delete', b: 'unlink', c: 'unlink', d: 'unlink', e: 'delete' }
    expect(summary(shownRows(links, choices), choices)).toBe('3 keep, 2 delete')
    expect(summary(shownRows(links, { a: 'unlink' }), { a: 'unlink' })).toBe('1 keep')
  })
})

describe('columnsOf: столбцы шапки — действия списка по порядку', () => {
  it('только действия, которые есть хотя бы в одной строке', () => {
    expect(columnsOf([row({ id: 'a', text: 'a', actions: ['delete', 'unlink'] }), row({ id: 'b', text: 'b', actions: ['unlink'] })])).toEqual(['unlink', 'delete'])
    expect(columnsOf([row({ id: 'a', text: 'a', actions: ['keep', 'rename'] })])).toEqual(['rename', 'keep'])
    expect(columnsOf([])).toEqual([])
  })
})

describe('предупреждения по Causes (№20, №45)', () => {
  const dto = row({ id: 'g1', text: 'request / user', kind: 'dto', actions: ['delete', 'keep'], default: 'delete', causes: ['root'] })
  const field = row({ id: 'g2', text: 'response / list', kind: 'field', actions: ['unlink', 'delete'], default: 'unlink', causes: ['g1'] })
  const notes = [
    { key: 'emptied:0', group: 'emptied' as const, text: 'endpoint search', causes: ['root'] },
    { key: 'manual:0', group: 'manual' as const, text: 'code of user changed', causes: ['g2'] },
  ]

  it('пункт с корнем правки виден всегда', () => {
    expect(relevantNotes(notes, [dto, field], {}).map((n) => n.text)).toContain('endpoint search')
  })

  it('пункт, привязанный к строке, виден только пока её выбор Delete или Rename', () => {
    expect(relevantNotes(notes, [dto, field], {}).map((n) => n.text)).not.toContain('code of user changed')
    expect(relevantNotes(notes, [dto, field], { g1: 'keep' }).map((n) => n.text)).toEqual(['endpoint search'])
    expect(relevantNotes(notes, [dto, field], { g1: 'delete', g2: 'delete' }).map((n) => n.text)).toEqual(['endpoint search', 'code of user changed'])
  })
})

describe('shownRows: цепочка из трёх уровней не зависит от порядка строк', () => {
  const chain = (): LinkRow[] => [
    row({ id: 'ctl', text: 'ctl', kind: 'endpoint', actions: ['rename', 'keep'], default: 'keep', causes: ['root'] }),
    row({ id: 'dto', text: 'dto', kind: 'dto', actions: ['rename', 'keep'], default: 'rename', causes: ['ctl'] }),
    row({ id: 'client', text: 'client', kind: 'client', actions: ['rename', 'keep'], default: 'rename', causes: ['dto'] }),
  ]

  it.each([
    ['прямой', [0, 1, 2]],
    ['обратный', [2, 1, 0]],
    ['перемешанный', [1, 2, 0]],
  ])('порядок %s: клиент виден на глубине 2', (_, order) => {
    const links = chain()
    const shuffled = order.map((i) => links[i])
    expect(shownRows(shuffled, {}).map((s) => [s.row.id, s.depth])).toEqual([['ctl', 0]])
    expect(shownRows(shuffled, { ctl: 'rename' }).map((s) => [s.row.id, s.depth])).toEqual([
      ['ctl', 0],
      ['dto', 1],
      ['client', 2],
    ])
  })
})
