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

describe('EntityForm: плюс «Колонка» в заголовке раздела (FAQ 5, 13)', () => {
  it('плюс с aria-label «Добавить колонку» стоит в строке заголовка «Колонки», до таблицы; текста «+ Колонка» нет', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body
    expect(html).toMatch(/<div class="section-header[^"]*">(?:(?!<\/div>)[\s\S])*?<h3>Колонки(?:<!--[^>]*-->)*<\/h3>(?:(?!<\/div>)[\s\S])*?aria-label="Добавить колонку"/)
    expect(html.indexOf('aria-label="Добавить колонку"')).toBeLessThan(html.indexOf('<table'))
    expect(html).not.toContain('+ Колонка')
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
    { id: 'r1', name: 'Parent', kind: 'belongs-to', table: 'category', via: 'parent_id', placeholder: '', warn: '', missing: [] },
    { id: 'r2', name: '', kind: 'has-many', table: 'category', via: 'parent_id', placeholder: 'Categories', warn: 'self', missing: [] },
    { id: 'r3', name: '', kind: 'has-many', table: 'article', via: 'author_id', placeholder: 'Articles1', warn: 'numbered', missing: [] },
    { id: 'r4', name: '', kind: 'belongs-to', table: 'user', via: 'user_id', placeholder: '', warn: '', missing: ['name'] },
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
  it('под колонками выводит раздел «Связи» со строкой на каждую связь: вид, таблица, через', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    expect(html.indexOf('>Связи<')).toBeGreaterThan(html.indexOf('>Колонки<'))
    expect(html).toContain('belongs-to')
    expect(html).toContain('has-many')
    expect(html).toContain('Parent')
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
  it('порядок: Имя, Тип, Длина, FK-таблица, Unique, Nullable, Default', () => {
    const html = render(EntityForm, { props: { node: entityNode() } }).body.replace(/<!--[\s\S]*?-->/g, '')
    const heads = [...html.matchAll(/<th[^>]*>([^<]*)<\/th>/g)].map((m) => m[1]).filter((h) => h !== '')
    expect(heads.slice(0, 7)).toEqual(['Имя', 'Тип', 'Длина', 'FK-таблица', 'Unique', 'Nullable', 'Default'])
  })
})

describe('EntityForm: предупреждение у условного имени связи', () => {
  it('⚠️ только у связей с warn (Categories, Articles1), пояснение — по причине', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html.match(/⚠️/g)).toHaveLength(2)
    expect(html).toContain('title="Имя по таблице: связь таблицы с самой собой. Задайте своё имя"')
    expect(html).toContain('title="Имя с номером: несколько FK на одну таблицу. Задайте своё имя"')
  })
})

describe('EntityForm: подсказка имени связи', () => {
  it('у связи без имени в пустом поле — подсказка (имя по таблице), у названной — нет', () => {
    const html = render(EntityForm, { props: { node: entityWithRelations() } }).body
    expect(html.match(/placeholder="Categories"/g)).toHaveLength(1)
    expect(html).not.toMatch(/value="Parent"[^>]*placeholder=|placeholder="[^"]+"[^>]*value="Parent"/)
  })
})
