import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import EntityForm from './EntityForm.svelte'

function entityNode() {
  const ent: TreeEntity = { draft: false, errors: [], id: 'ent', saved_name: '', name: 'item', attributes: [], m2m: false, link_columns: [], link_tables: [], relations: [] }
  const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: true, has_api: false, requests: [], responses: [],
    fixed: true, entities: [ent], controllers: [],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ent')
  if (!node) throw new Error('нет узла таблицы')
  return node
}

describe('EntityForm: «+ created_at», «+ updated_at», «+ deleted_at» после «+ Колонка»', () => {
  it('кнопки после «+ Колонка»; кнопки колонки, которая уже есть, нет', () => {
    const node = entityNode()
    ;(node.data as TreeEntity).attributes = [{ ek_column: '', ek_service: '', ek_table: '', ek_type: '', id: 'c', saved_name: '', saved_type: '', name_db: 'created_at', type: 'datetime', length: 0, default: '',
      fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false, unique: false, link: false, pk_row: false,
      draft: false, errors: [] }]
    const html = render(EntityForm, { props: { node } }).body.replace(/<!--[\s\S]*?-->/g, '')
    const at = (name: string) => html.indexOf(`aria-label="Add column ${name}"`)
    expect(at('created_at')).toBe(-1)
    expect(at('updated_at')).toBeGreaterThan(html.indexOf('aria-label="Add column"'))
    expect(at('deleted_at')).toBeGreaterThan(at('updated_at'))
    expect(html).not.toMatch(/<button[^>]*disabled[^>]*aria-label="Add column/)
    expect(html).toMatch(/<button class="icon-button add[^>]*aria-label="Add column"/)
    expect(html).toMatch(/<button class="icon-button muted[^>]*aria-label="Add column updated_at"/)
  })
})

describe('EntityForm: «+ Колонка» внизу таблицы колонок', () => {
  it('плюс «Колонка» после таблицы колонок, до раздела «Связи»', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body
    const plus = listAddAt(html, 'Add column', 'Column')
    expect(plus).toBeGreaterThan(html.indexOf('</table>'))
    expect(plus).toBeLessThan(html.indexOf('>Relations<'))
  })
})

describe('EntityForm: поле «Имя» (FAQ 15)', () => {
  it('поле называется «Имя», текста «Имя таблицы» нет', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html).not.toContain('Table name')
    expect(html).toMatch(/<span class="title[^"]*">\s*Name\s*<\/span>/)
  })
})

describe('EntityForm: подписи «Таблица» над заголовком нет (FAQ 20)', () => {
  it('нет элемента с текстом «Таблица»', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html.slice(0, html.indexOf('>Columns<'))).not.toMatch(/>\s*Table\s*</)
  })
})

function entityWithRelations() {
  const relations = [
    { id: 'r1', name: 'Parent', kind: 'belongs-to', table: 'category', join_from: 'parent_id', join_to: 'id', placeholder: '', warn: '', errors: [] },
    { id: 'r2', name: '', kind: 'has-many', table: 'category', join_from: 'id', join_to: 'parent_id', placeholder: 'Categories', warn: 'self', errors: [] },
    { id: 'r3', name: '', kind: 'has-many', table: 'article', join_from: 'id', join_to: 'author_id', placeholder: 'Articles1', warn: 'numbered', errors: [] },
    { id: 'r4', name: '', kind: 'belongs-to', table: 'user', join_from: 'user_id', join_to: 'id', placeholder: '', warn: '', errors: [{ name: 'name', confirm: false, message: 'required' }] },
  ]
  const ent: TreeEntity = { draft: false, errors: [], id: 'ent', saved_name: '', name: 'category', attributes: [], m2m: false, link_columns: [], link_tables: [], relations }
  const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: true, has_api: false, requests: [], responses: [],
    fixed: true, entities: [ent], controllers: [],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ent')
  if (!node) throw new Error('нет узла таблицы')
  return node
}

describe('EntityForm: раздел «Связи» (FAQ 36)', () => {
  it('под колонками выводит раздел «Связи»: столбцы Имя, Тип, Таблица, JoinFrom, JoinTo', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html.indexOf('>Relations<')).toBeGreaterThan(html.indexOf('>Columns<'))
    expect(html).toContain('belongs-to')
    expect(html).toContain('has-many')
    expect(html).toContain('Parent')
    const relations = html.slice(html.indexOf('>Relations<'))
    const heads = [...relations.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1])
    expect(heads).toEqual(['Name', 'Type', 'Table', 'JoinFrom', 'JoinTo'])
    expect(relations).toContain('value="parent_id"')
  })

  it('связь без имени помечена незаполненной', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html).toContain('not filled')
  })

  it('кнопок добавления и удаления связей нет', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html).not.toContain('Add relation')
  })
})

describe('EntityForm: обязательное имя (№21)', () => {
  it('имя выводится значением поля, подсказки по умолчанию нет', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body
    expect(html).toMatch(/<input type="text" aria-label="Name"[^>]*value="item"/)
    expect(html).not.toContain('placeholder="item"')
  })
})

describe('EntityForm: столбцы таблицы колонок', () => {
  it('порядок: Имя, Тип, FK/EK-таблица, Длина, Unique, Nullable, Default', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    const heads = [...html.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1]).filter((h) => h !== '')
    expect(heads.slice(0, 7)).toEqual(['Name', 'Type', 'FK / EK table', 'Length', 'Unique', 'Nullable', 'Default'])
  })
})

describe('EntityForm: предупреждение у условного имени связи', () => {
  it('поля имени связи с warn (Categories, Articles1) — в жёлтой рамке, под полем «change me»; у остальных нет', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html.match(/<div class="field[^"]*\bwarned\b/g)).toHaveLength(2)
    expect(html.match(/<span class="message[^"]*\bwarning\b[^"]*">change me<\/span>/g)).toHaveLength(2)
  })
})

describe('EntityForm: подсказка имени связи', () => {
  it('у связи без имени в пустом поле — подсказка (имя по таблице), у названной — нет', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html.match(/placeholder="Categories"/g)).toHaveLength(1)
    expect(html).not.toMatch(/value="Parent"[^>]*placeholder=|placeholder="[^"]+"[^>]*value="Parent"/)
  })
})

describe('EntityForm: кнопка «auto» у Default', () => {
  const col = (over: object) => ({ id: 'c', saved_name: '', saved_type: '', name_db: 'c', type: 'int', length: 0, default: '',
    fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false, unique: false, link: false, pk_row: false,
    draft: false, errors: [], ...over })
  const html = (attrs: object[]) => {
    const node = entityNode()
    ;(node.data as TreeEntity).attributes = attrs as TreeEntity['attributes']
    return render(EntityForm, { props: { node } }).body
  }

  it('подсказка — значение по типу, у Nullable — NULL', () => {
    expect(html([col({ type: 'json' })])).toContain(`title="Default value: '{}'"`)
    expect(html([col({ type: 'json', nullable: true })])).toContain('title="Default value: NULL"')
  })

  const disabled = (h: string) => /<button[^>]*aria-label="Default auto"[^>]*disabled/.test(h)

  it('недоступна, если default уже такой и у FK без Nullable', () => {
    expect(disabled(html([col({ default: '0' })]))).toBe(true)
    expect(disabled(html([col({ type: 'fk' })]))).toBe(true)
    expect(disabled(html([col({})]))).toBe(false)
  })
})

describe('EntityForm: строка PK', () => {
  it('Unique отмечен и заблокирован, кнопки удаления и переключения PK нет — и у связки', () => {
    const node = entityNode()
    const data = node.data as TreeEntity
    data.m2m = true
    data.attributes = [{ ek_column: '', ek_service: '', ek_table: '', ek_type: '', id: 'pk', saved_name: '', saved_type: '', name_db: 'id', type: 'int', length: 0, default: '',
      fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: true, unique: false, link: false, pk_row: true,
      draft: false, errors: [] }]
    const html = render(EntityForm, { props: { node } }).body
    const unique = html.match(/<input[^>]*aria-label="Unique"[^>]*>/)?.[0] ?? ''
    expect(unique).toContain('checked')
    expect(unique).toContain('disabled')
    expect(html).not.toMatch(/(Disable|Enable) PK/)
    expect(html).not.toContain('aria-label="Delete column"')
  })
})
