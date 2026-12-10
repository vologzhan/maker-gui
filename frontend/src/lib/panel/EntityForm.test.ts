import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import EntityForm from './EntityForm.svelte'

function entityNode(defaultName = false) {
  const ent: TreeEntity = { id: 'ent', name: 'item', default_name: defaultName, attributes: [], m2m: false, relations: [] }
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: true, has_controllers: false,
    has_fields: false, fixed: true, entities: [ent], controllers: [],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ent')
  if (!node) throw new Error('нет узла таблицы')
  return node
}

describe('EntityForm: «+ created_at», «+ updated_at», «+ deleted_at» после «+ Колонка»', () => {
  it('кнопки после «+ Колонка»; кнопки колонки, которая уже есть, нет', () => {
    const node = entityNode()
    ;(node.data as TreeEntity).attributes = [{ default_name: false, id: 'c', name_db: 'created_at', type: 'datetime', length: 0, default: '',
      fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false, unique: false, link: false, pk_row: false,
      draft: false, missing: [], error: '' }]
    const html = render(EntityForm, { props: { node } }).body.replace(/<!--[\s\S]*?-->/g, '')
    const at = (name: string) => html.indexOf(`aria-label="Добавить колонку ${name}"`)
    expect(at('created_at')).toBe(-1)
    expect(at('updated_at')).toBeGreaterThan(html.indexOf('aria-label="Добавить колонку"'))
    expect(at('deleted_at')).toBeGreaterThan(at('updated_at'))
    expect(html).not.toMatch(/<button[^>]*disabled[^>]*aria-label="Добавить колонку/)
  })
})

describe('EntityForm: «+ Колонка» внизу таблицы колонок', () => {
  it('плюс «Колонка» после таблицы колонок, до раздела «Связи»', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body
    const plus = listAddAt(html, 'Добавить колонку', 'Колонка')
    expect(plus).toBeGreaterThan(html.indexOf('</table>'))
    expect(plus).toBeLessThan(html.indexOf('>Связи<'))
  })
})

describe('EntityForm: поле «Имя» (FAQ 15)', () => {
  it('поле называется «Имя», текста «Имя таблицы» нет', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html).not.toContain('Имя таблицы')
    expect(html).toMatch(/<span class="title[^"]*">\s*Имя\s*<\/span>/)
  })
})

describe('EntityForm: подписи «Таблица» над заголовком нет (FAQ 20)', () => {
  it('нет элемента с текстом «Таблица»', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    // заголовок страницы — до раздела «Колонки»; столбец «Таблица» раздела «Связи» (FAQ 36) сюда не относится
    expect(html.slice(0, html.indexOf('>Колонки<'))).not.toMatch(/>\s*Таблица\s*</)
  })
})

function entityWithRelations() {
  const relations = [
    { id: 'r1', name: 'Parent', kind: 'belongs-to', table: 'category', join_from: 'parent_id', join_to: 'id', placeholder: '', warn: '', missing: [] },
    { id: 'r2', name: '', kind: 'has-many', table: 'category', join_from: 'id', join_to: 'parent_id', placeholder: 'Categories', warn: 'self', missing: [] },
    { id: 'r3', name: '', kind: 'has-many', table: 'article', join_from: 'id', join_to: 'author_id', placeholder: 'Articles1', warn: 'numbered', missing: [] },
    { id: 'r4', name: '', kind: 'belongs-to', table: 'user', join_from: 'user_id', join_to: 'id', placeholder: '', warn: '', missing: ['name'] },
  ]
  const ent: TreeEntity = { id: 'ent', name: 'category', default_name: false, attributes: [], m2m: false, relations }
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'svc', name: 'svc', template: 'maker', has_entities: true, has_controllers: false,
    has_fields: false, fixed: true, entities: [ent], controllers: [],
  }
  const node = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.id === 'ent')
  if (!node) throw new Error('нет узла таблицы')
  return node
}

describe('EntityForm: раздел «Связи» (FAQ 36)', () => {
  it('под колонками выводит раздел «Связи»: столбцы Имя, Тип, Таблица, JoinFrom, JoinTo', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html.indexOf('>Связи<')).toBeGreaterThan(html.indexOf('>Колонки<'))
    expect(html).toContain('belongs-to')
    expect(html).toContain('has-many')
    expect(html).toContain('Parent')
    const relations = html.slice(html.indexOf('>Связи<'))
    const heads = [...relations.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1])
    expect(heads).toEqual(['Имя', 'Тип', 'Таблица', 'JoinFrom', 'JoinTo'])
    expect(relations).toContain('value="parent_id"')
  })

  it('связь без имени помечена незаполненной', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html).toContain('не заполнено')
  })

  it('кнопок добавления и удаления связей нет', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html).not.toContain('Добавить связь')
  })
})

describe('EntityForm: имя по умолчанию', () => {
  it('поле пустое, имя показано подсказкой (placeholder)', () => {
    const html = render(EntityForm, { props: { node: entityNode(true) } }).body
    expect(html).toMatch(/<input type="text" aria-label="Имя"[^>]*value=""[^>]*placeholder="item"|<input type="text" aria-label="Имя"[^>]*placeholder="item"[^>]*value=""/)
  })

  it('у заданного имени подсказки нет', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body
    expect(html).not.toContain('placeholder="item"')
  })
})

describe('EntityForm: столбцы таблицы колонок', () => {
  it('порядок: Имя, Тип, FK-таблица, Длина, Unique, Nullable, Default', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    const heads = [...html.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1]).filter((h) => h !== '')
    expect(heads.slice(0, 7)).toEqual(['Имя', 'Тип', 'FK-таблица', 'Длина', 'Unique', 'Nullable', 'Default'])
  })
})

describe('EntityForm: предупреждение у условного имени связи', () => {
  it('значка нет; поле имени связи с warn (Categories, Articles1) в жёлтой рамке, под полем — «change me»', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html).not.toContain('⚠️')
    const relations = html.slice(html.indexOf('>Связи<'))
    expect(relations.match(/<label class="field[^"]*\bwarned\b/g)).toHaveLength(2)
    expect(relations).not.toMatch(/\binvalid\b/)
    expect(relations.match(/<span class="warning[^"]*">change me<\/span>/g)).toHaveLength(2)
    expect(relations).not.toContain('title="change me"')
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
  const col = (over: object) => ({ default_name: false, id: 'c', name_db: 'c', type: 'int', length: 0, default: '',
    fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key: false, unique: false, link: false, pk_row: false,
    draft: false, missing: [], error: '', ...over })
  const html = (attrs: object[]) => {
    const node = entityNode()
    ;(node.data as TreeEntity).attributes = attrs as TreeEntity['attributes']
    return render(EntityForm, { props: { node } }).body
  }

  it('подсказка — значение по типу, у Nullable — NULL', () => {
    expect(html([col({ type: 'json' })])).toContain(`title="Значение по умолчанию: '{}'"`)
    expect(html([col({ type: 'json', nullable: true })])).toContain('title="Значение по умолчанию: NULL"')
  })

  /** Кнопка «auto» недоступна: в её теге есть disabled. */
  const disabled = (h: string) => /<button[^>]*aria-label="Default auto"[^>]*disabled/.test(h)

  it('недоступна, если default уже такой и у FK без Nullable', () => {
    expect(disabled(html([col({ default: '0' })]))).toBe(true)
    expect(disabled(html([col({ type: 'fk' })]))).toBe(true)
    expect(disabled(html([col({})]))).toBe(false)
  })
})

describe('EntityForm: PK связки — кнопка «enable»/«disable» вместо чекбокса (FAQ 40)', () => {
  const pk = (primary_key: boolean) => ({ default_name: false, id: 'pk', name_db: 'id', type: 'int', length: 0, default: '',
    fk_table: '', fk_column: '', fk_type: '', nullable: false, primary_key, unique: false, link: false, pk_row: true,
    draft: false, missing: [], error: '' })
  const html = (m2m: boolean, primary_key: boolean) => {
    const node = entityNode()
    const data = node.data as TreeEntity
    data.m2m = m2m
    data.attributes = [pk(primary_key)] as TreeEntity['attributes']
    return render(EntityForm, { props: { node } }).body
  }

  it('включённый PK — «disable», выключенный — «enable»; чекбокса «Включить» нет', () => {
    expect(html(true, true)).toMatch(/aria-label="Выключить PK"[^>]*>disable<\/button>/)
    expect(html(true, false)).toMatch(/aria-label="Включить PK"[^>]*>enable<\/button>/)
    expect(html(true, true)).not.toContain('aria-label="Включить"')
  })

  it('у обычной таблицы кнопки нет', () => {
    expect(html(false, true)).not.toContain('>disable<')
  })
})
