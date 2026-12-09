import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeEntity, TreeService } from '../../api/response/tree'
import { buildTree, flatten, type TreeNode } from '../tree'
import SectionPanel from './SectionPanel.svelte'

function entitiesSection(): TreeNode {
  const ent: TreeEntity = { default_name: false, id: 'ent', name: 'product', attributes: [] }
  const svc: TreeService = { default_name: false, has_migrations: true, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: true, has_controllers: false,
    has_fields: false, fixed: false, entities: [ent], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'entities')
  if (!section) throw new Error('нет раздела таблиц')
  return section
}

/** SSR вставляет комментарии `<!---->` между узлами: для проверок разметки убираем их. */
const strip = (html: string) => html.replace(/<!--[\s\S]*?-->/g, '')

function controllersSection(): TreeNode {
  const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
    id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
    has_fields: false, fixed: false, entities: [], controllers: [],
  }
  const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
  if (!section) throw new Error('нет раздела контроллеров')
  return section
}

describe('SectionPanel: группы с endpoint (TASK 17, 18, 21, 22, FAQ 9)', () => {
  it('у каждой группы путь, строка endpoint «имя · метод · путь»; плюс «Добавить endpoint» стоит перед корзиной в строке группы', () => {
    const ep = { default_name: false, id: 'ep', name: 'list', method: 'post', path: '/list', full_path: '/api/item/list', draft: false, missing: [], request: [], response: [] }
    const svc: TreeService = { default_name: false, has_migrations: false, migration: null,
      id: 'go', name: 'shop', template: 'go', has_entities: false, has_controllers: true,
      has_fields: false, fixed: false, entities: [],
      controllers: [{ default_name: false, id: 'ctl', name: 'item', path: '/api/item', dtos: [], endpoints: [ep] }],
    }
    const section = flatten(buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })).find((n) => n.kind === 'controllers')
    if (!section) throw new Error('нет раздела контроллеров')
    const html = render(SectionPanel, { props: { node: section } }).body
    expect(html).toContain('/api/item')
    expect(html).toContain('list · POST · /api/item/list')
    const plus = html.indexOf('aria-label="Добавить endpoint"')
    expect(plus).toBeGreaterThan(-1)
    expect(plus).toBeLessThan(html.indexOf('aria-label="Удалить контроллер"'))
    expect(html).not.toContain('+ Endpoint')
  })
})

describe('SectionPanel: заголовок раздела групп контроллеров (TASK 20, FAQ 5, 11)', () => {
  it('заголовок — «Контроллеры», плюс «Добавить контроллер» в той же строке', () => {
    const html = render(SectionPanel, { props: { node: controllersSection() } }).body
    expect(html).toMatch(/<div class="section-header[^"]*">(?:(?!<\/div>)[\s\S])*?<h2>Контроллеры(?:<!--[^>]*-->)*<\/h2>(?:(?!<\/div>)[\s\S])*?aria-label="Добавить контроллер"/)
    expect(html).not.toContain('+ Добавить контроллер')
  })
})

describe('SectionPanel: список детей, плюс в заголовке и удаление в строке (FAQ 5, 11)', () => {
  it('показывает таблицы, плюс «Добавить таблицу» в заголовке раздела и корзину в строке', () => {
    const html = render(SectionPanel, { props: { node: entitiesSection() } }).body
    expect(html).toContain('product')
    expect(html).toMatch(/<div class="section-header[^"]*">(?:(?!<\/div>)[\s\S])*?aria-label="Добавить таблицу"/)
    expect(html).not.toContain('+ Добавить таблицу')
    expect(html).toContain('aria-label="Удалить таблицу"')
  })
})

describe('SectionHeader: действия сразу за заголовком, без прижатия вправо (TASK 9, FAQ 5)', () => {
  it('блок действий идёт непосредственно после h2 в общем контейнере заголовка', () => {
    const html = strip(render(SectionPanel, { props: { node: controllersSection() } }).body)
    expect(html).toMatch(/<div class="section-header[^"]*"><h2>Контроллеры<\/h2>\s*<div class="actions[^"]*">/)
  })
})
