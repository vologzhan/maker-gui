import { describe, expect, it } from 'vitest'
import { linkViews, noteViews } from './linkedView'

describe('linkViews: строки ответа сервера — строки окна', () => {
  it('подпись — текст строки, метки m2m и draft, owner по умолчанию null', () => {
    const [table, column] = linkViews([
      { id: 't', text: 'post_tag', kind: 'table', actions: ['unlink', 'delete'], default: 'unlink', causes: ['post'], m2m: true, draft: true },
      { id: 'c', text: 'log.post_tag_id', kind: 'column', actions: ['unlink'], default: 'unlink', causes: ['t'], owner: 't', draft: false },
    ])
    expect(table).toMatchObject({ id: 't', cells: [{ caption: 'Table', value: 'post_tag' }], marks: ['m2m', 'draft'], owner: null })
    expect(column).toMatchObject({ id: 'c', cells: [{ caption: 'Table', value: 'log' }, { caption: 'Column', value: 'post_tag_id' }], marks: [], owner: 't' })
  })

  it('переименование — подпись «старое → новое», пустое new_name подпись не меняет', () => {
    const row = { id: 'c', text: 'product_tag.product_id', kind: 'column', actions: ['rename', 'keep'], default: 'rename', causes: ['p'], draft: false }
    const labels = linkViews([{ ...row, new_name: 'article_id_2' }, { ...row, id: 'd', new_name: '' }]).map((l) => l.cells.map((c) => `${c.caption}: ${c.value}`).join(' '))
    expect(labels).toEqual(['Table: product_tag Column: product_id → article_id_2', 'Table: product_tag Column: product_id'])
  })

  it('переименование таблицы — как у колонки: слева таблица, справа изменение', () => {
    const [row] = linkViews([{ id: 't', text: 'user_profile', new_name: 'people_profile', kind: 'table', actions: ['rename', 'keep'], default: 'rename', causes: ['u'], m2m: true, draft: false }])
    expect(row.cells).toEqual([{ caption: 'Table', value: 'user_profile' }, { caption: 'Name', value: 'user_profile → people_profile' }])
  })
})

describe('noteViews: предупреждения по группам (№3, замечание 1)', () => {
  it('один endpoint в двух группах — разные ключи и своя группа у каждого', () => {
    const notes = [...noteViews([{ text: 'user / get', causes: ['d'] }], 'emptied'), ...noteViews([{ text: 'user / get', causes: ['d'] }], 'manual')]
    expect(notes.map((n) => n.group)).toEqual(['emptied', 'manual'])
    expect(new Set(notes.map((n) => n.key)).size).toBe(2)
  })
})
