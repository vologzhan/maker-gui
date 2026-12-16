import { describe, expect, it } from 'vitest'
import { linkViews, noteViews } from './linkedView'

describe('linkViews: строки ответа сервера — строки окна', () => {
  it('подпись — текст строки, метки m2m и draft, owner по умолчанию null', () => {
    const [table, column] = linkViews([
      { id: 't', text: 'post_tag', kind: 'table', actions: ['unlink', 'delete'], default: 'unlink', causes: ['post'], m2m: true, draft: true, service: 'shop' },
      { id: 'c', text: 'log.post_tag_id', kind: 'column', actions: ['unlink'], default: 'unlink', causes: ['t'], owner: 't', draft: false, service: 'shop' },
    ], 'shop')
    expect(table).toMatchObject({ id: 't', cells: [{ caption: 'Table', value: 'post_tag' }], marks: ['m2m', 'draft'], owner: null })
    expect(column).toMatchObject({ id: 'c', cells: [{ caption: 'Table', value: 'log' }, { caption: 'Column', value: 'post_tag_id' }], marks: [], owner: 't' })
  })

  it('переименование — подпись «старое → новое», пустое new_name подпись не меняет', () => {
    const row = { id: 'c', text: 'product_tag.product_id', kind: 'column', actions: ['rename', 'keep'], default: 'rename', causes: ['p'], draft: false, service: 'shop' }
    const labels = linkViews([{ ...row, new_name: 'article_id_2' }, { ...row, id: 'd', new_name: '' }], 'shop').map((l) => l.cells.map((c) => `${c.caption}: ${c.value}`).join(' '))
    expect(labels).toEqual(['Table: product_tag Column: product_id → article_id_2', 'Table: product_tag Column: product_id'])
  })

  it('переименование таблицы — как у колонки: слева таблица, справа изменение', () => {
    const [row] = linkViews([{ id: 't', text: 'user_profile', new_name: 'people_profile', kind: 'table', actions: ['rename', 'keep'], default: 'rename', causes: ['u'], m2m: true, draft: false, service: 'shop' }], 'shop')
    expect(row.cells).toEqual([{ caption: 'Table', value: 'user_profile' }, { caption: 'Name', value: 'user_profile → people_profile' }])
  })
})

describe('noteViews: предупреждения по группам (№3, замечание 1)', () => {
  it('один endpoint в двух группах — разные ключи и своя группа у каждого', () => {
    const notes = [...noteViews([{ text: 'user / get', causes: ['d'], service: '' }], 'emptied'), ...noteViews([{ text: 'user / get', causes: ['d'], service: '' }], 'manual')]
    expect(notes.map((n) => n.group)).toEqual(['emptied', 'manual'])
    expect(new Set(notes.map((n) => n.key)).size).toBe(2)
  })
})

describe('linkViews: «Service: <название>» (№11)', () => {
  const column = (id: string, service: string) => ({ id, text: `post.${id}`, kind: 'column', actions: ['delete'], default: 'delete', causes: ['t'], draft: false, service })

  it('строки текущего и другого сервиса — у обеих подпись сервиса', () => {
    const views = linkViews([column('a', 'shop'), column('b', 'billing')], 'shop')
    expect(views.map((v) => v.cells[0])).toEqual([
      { caption: 'Service', value: 'shop' },
      { caption: 'Service', value: 'billing' },
    ])
  })

  it('только строки текущего сервиса — подписи нет', () => {
    const [view] = linkViews([column('a', 'shop')], 'shop')
    expect(view.cells.map((c) => c.caption)).toEqual(['Table', 'Column'])
  })

  it('строки другого сервиса без текущего — подпись есть', () => {
    const [view] = linkViews([column('a', 'billing')], 'shop')
    expect(view.cells[0]).toEqual({ caption: 'Service', value: 'billing' })
  })
})

describe('noteViews: подпись сервиса в предупреждениях', () => {
  it('предупреждение другого сервиса — с «Service: …» перед текстом', () => {
    const [note] = noteViews([{ text: 'user / get', causes: ['d'], service: 'billing' }], 'external', 'shop')
    expect(note.text).toBe('Service: billing, user / get')
  })

  it('предупреждение текущего сервиса — текст как есть', () => {
    const [note] = noteViews([{ text: 'user / get', causes: ['d'], service: 'shop' }], 'manual', 'shop')
    expect(note.text).toBe('user / get')
  })
})
