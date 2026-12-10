import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten } from '../tree'
import EntityForm from './EntityForm.svelte'

function entityNode() {
  const ent: TreeEntity = { id: 'ent', name: 'item', default_name: false, attributes: [], m2m: false, relations: [] }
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
    { id: 'r1', name: 'Parent', kind: 'belongs-to', table: 'category', via: 'parent_id', missing: [] },
    { id: 'r2', name: '', kind: 'has-many', table: 'category', via: 'parent_id', missing: ['name'] },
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
