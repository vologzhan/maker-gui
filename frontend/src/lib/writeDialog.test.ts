import { describe, expect, it } from 'vitest'
import type { TreeAttribute } from '../api/response/tree'
import { attributeDialog, linkTableDialog, renameTableDialog } from './writeDialog'

const col = (over: Partial<TreeAttribute> = {}): TreeAttribute => ({ ek_service: '', ek_table: '', ek_column: '', ek_type: '', 
  id: 'a', saved_name: '', saved_type: '', name_db: 'user_id', default: '', fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false,
  draft: false, type: 'int', length: 0, unique: false, link: false, pk_row: false, errors: [], ...over,
})

const named = (name: string, saved_name = '') => ({ name, saved_name })

describe('writeDialog: заголовки и предупреждения окна правки', () => {
  it('переименование таблицы — «Rename table»', () => {
    expect(renameTableDialog(named('post'), 'article')).toMatchObject({ title: 'Rename table "post" to "article"?', text: '', confirmLabel: 'Rename' })
  })

  it('связка без смены имени — «Change many-to-many», с сменой — переименование', () => {
    expect(linkTableDialog(named('post_tag'), 'post_tag').title).toBe('Change many-to-many of "post_tag"?')
    expect(linkTableDialog(named('post_tag'), 'post_user').title).toBe('Rename table "post_tag" to "post_user"?')
  })

  it('смена типа PK: ключ пересоздаётся, с потерей значений и предупреждением NOT NULL', () => {
    const dlg = attributeDialog(named('user'), col({ id: 'id', name_db: 'id', pk_row: true, primary_key: true }), { type: 'uuid' }, { pk_name: 'uuid', pk_type: 'uuid', recreated: 3, not_null: true })
    expect(dlg.title).toBe('Change primary key of "user"?')
    expect(dlg.text).toBe('Type: int → uuid')
    expect(dlg.warning).toBe('Current values of the key and its linked columns will be lost.\nThe migration may fail: some linked columns are NOT NULL and their tables may have rows.')
  })

  it('значения не пересоздаются (таблица из неприменённой миграции) — предупреждения нет', () => {
    const dlg = attributeDialog(named('user'), col({ name_db: 'id', pk_row: true, primary_key: true }), { type: 'uuid' }, { pk_name: 'uuid', pk_type: 'uuid', recreated: 0, not_null: false })
    expect(dlg.title).toBe('Change primary key of "user"?')
    expect(dlg.warning).toBe('')
  })

  it('переименование колонки и прочие правки', () => {
    expect(attributeDialog(named('post'), col(), { name_db: 'author_id' }, {}).title).toBe('Rename column "user_id" to "author_id"?')
    expect(attributeDialog(named('post'), col(), { nullable: true }, {}).title).toBe('Change column "user_id"?')
  })

  it('имя стёрто в черновике — переименование от имени на диске', () => {
    const erased = col({ name_db: '', saved_name: 'id', saved_type: 'int', pk_row: true, draft: true })
    expect(attributeDialog(named('user'), erased, { name_db: 'uuid' }, {}).title).toBe('Rename column "id" to "uuid"?')
    expect(renameTableDialog(named('', 'post'), 'article').title).toBe('Rename table "post" to "article"?')
    expect(linkTableDialog(named('', 'post_tag'), 'post_tag').title).toBe('Change many-to-many of "post_tag"?')
  })

  it('тип PK изменён в черновике раньше имени — окно показывает и тип, и имя, с предупреждением', () => {
    const changed = col({ name_db: '', saved_name: 'id', type: 'uuid', saved_type: 'int', pk_row: true, draft: true })
    const dlg = attributeDialog(named('', 'user'), changed, { name_db: 'uuid' }, { pk_name: 'uuid', pk_type: 'uuid', recreated: 1 })
    expect(dlg.title).toBe('Change primary key of "user"?')
    expect(dlg.text).toBe('Type: int → uuid, Name: id → uuid')
    expect(dlg.warning).not.toBe('')
  })
})
