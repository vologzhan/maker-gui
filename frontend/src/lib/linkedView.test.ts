import { describe, expect, it } from 'vitest'
import { linkViews } from './linkedView'

describe('linkViews: строки ответа сервера — строки окна', () => {
  it('подпись — текст строки, метки m2m и draft, owner по умолчанию null', () => {
    const [table, column] = linkViews([
      { id: 't', text: 'post_tag', kind: 'table', actions: ['unlink', 'delete'], default: 'unlink', causes: ['post'], m2m: true, draft: true },
      { id: 'c', text: 'log.post_tag_id', kind: 'column', actions: ['unlink'], default: 'unlink', causes: ['t'], owner: 't', draft: false },
    ])
    expect(table).toMatchObject({ id: 't', label: 'post_tag', marks: ['m2m', 'draft'], owner: null })
    expect(column).toMatchObject({ id: 'c', label: 'log.post_tag_id', marks: [], owner: 't' })
  })

  it('переименование — подпись «старое → новое», пустое new_name подпись не меняет', () => {
    const row = { id: 'c', text: 'product_tag.product_id', kind: 'column', actions: ['rename', 'keep'], default: 'rename', causes: ['p'], draft: false }
    const labels = linkViews([{ ...row, new_name: 'article_id_2' }, { ...row, id: 'd', new_name: '' }]).map((l) => l.label)
    expect(labels).toEqual(['product_tag.product_id → article_id_2', 'product_tag.product_id'])
  })
})
