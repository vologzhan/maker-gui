import { describe, expect, it } from 'vitest'
import type { TreeAttribute } from '../api/response/tree'
import { attributeDialog, linkTableDialog, renameTableDialog } from './writeDialog'

const col = (over: Partial<TreeAttribute> = {}): TreeAttribute => ({
  id: 'a', name_db: 'user_id', default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
  draft: false, type: 'int', length: 0, unique: false, link: false, pk_row: false, errors: [], ...over,
})

describe('writeDialog: заголовки и предупреждения окна правки', () => {
  it('переименование таблицы — «Rename table» с фразой об автоимени', () => {
    expect(renameTableDialog('post', 'article')).toMatchObject({ title: 'Rename table "post" to "article"?', text: 'Auto-generated names that can follow:', confirmLabel: 'Rename' })
  })

  it('связка без смены имени — «Change many-to-many», с сменой — переименование', () => {
    expect(linkTableDialog('post_tag', 'post_tag').title).toBe('Change many-to-many of "post_tag"?')
    expect(linkTableDialog('post_tag', 'post_user').title).toBe('Rename table "post_tag" to "post_user"?')
  })

  it('смена типа PK: ключ пересоздаётся, с числом связей и предупреждением NOT NULL', () => {
    const dlg = attributeDialog('user', [], col({ id: 'id', name_db: 'id', pk_row: true, primary_key: true }), { type: 'uuid' }, { pk_name: 'uuid', pk_type: 'uuid', recreated: 3, not_null: true })
    expect(dlg.title).toBe('Change primary key of "user"?')
    expect(dlg.text).toBe('id int → uuid uuid')
    expect(dlg.warning).toBe('The key and 3 linked columns will be recreated. Their current values will be lost. The migration may fail: some linked columns are NOT NULL and their tables may have rows.')
  })

  it('значения не пересоздаются (таблица из неприменённой миграции) — предупреждения нет', () => {
    const dlg = attributeDialog('user', [], col({ name_db: 'id', pk_row: true, primary_key: true }), { type: 'uuid' }, { pk_name: 'uuid', pk_type: 'uuid', recreated: 0, not_null: false })
    expect(dlg.title).toBe('Change primary key of "user"?')
    expect(dlg.warning).toBe('')
  })

  it('отключение PK связки — опасная кнопка и состав ключа из двух колонок', () => {
    const dlg = attributeDialog('post_tag', ['post_id', 'tag_id'], col({ name_db: 'id', pk_row: true, primary_key: true }), { primary_key: false }, {})
    expect(dlg).toMatchObject({ title: 'Disable primary key of "post_tag"?', text: 'The key becomes post_id + tag_id.', confirmLabel: 'Disable PK', confirmVariant: 'danger' })
  })

  it('переименование колонки и прочие правки', () => {
    expect(attributeDialog('post', [], col(), { name_db: 'author_id' }, {}).title).toBe('Rename column "user_id" to "author_id"?')
    expect(attributeDialog('post', [], col(), { nullable: true }, {}).title).toBe('Change column "user_id"?')
  })
})
