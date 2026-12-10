import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, type TreeNode } from '../tree'
import HomePanel from './HomePanel.svelte'

const svc = (over: Partial<TreeService>): TreeService => ({ default_name: false, has_migrations: false, migration: null,
  id: 'x', name: 'x', template: 'go', has_entities: false, has_controllers: false, has_fields: false, fixed: false,
  entities: [], controllers: [], ...over,
})

function roots(): TreeNode[] {
  const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [
    svc({ id: 'a', name: 'shop', template: 'go' }),
    svc({ id: 'm', name: 'maker-gui', template: 'maker', fixed: true }),
  ] }
  return buildTree(data)
}

/** Строка заголовка «Сервисы»: h2 и кнопка «Добавить сервис» в одном div (SectionHeader). */
const HEADER_RE = /<div class="section-header[^"]*">(?:<!--[^>]*-->)*<h2>Сервисы(?:<!--[^>]*-->)*<\/h2>(?:(?!<\/div>)[\s\S])*?aria-label="Добавить сервис"/

describe('HomePanel: главная «Сервисы» (TASK 1; FAQ 2, 3, 4)', () => {
  it('заголовок «Сервисы» и «+ Добавить сервис» в одной строке', () => {
    const html = render(HomePanel, { props: { services: roots() } }).body
    expect(html).toMatch(HEADER_RE)
  })

  it('«↻ Перечитать с диска» под заголовком', () => {
    const html = render(HomePanel, { props: { services: roots() } }).body
    const at = (s: string) => html.indexOf(s)
    expect(at('↻ Перечитать с диска')).toBeGreaterThan(at('<h2>Сервисы</h2>'))
    expect(at('↻ Перечитать с диска')).toBeGreaterThan(at('aria-label="Добавить сервис"'))
  })

  it('у каждого сервиса имя и шаблон серым; корзина «Удалить сервис» только у нефиксированного', () => {
    const html = render(HomePanel, { props: { services: roots() } }).body
    expect(html).toContain('shop')
    expect(html).toContain('maker-gui')
    expect(html).toContain('>go<')
    expect(html).toContain('>maker<')
    expect(html.match(/aria-label="Удалить сервис"/g)).toHaveLength(1)
  })

  it('без сервисов — подсказка «Пока пусто.»', () => {
    const html = render(HomePanel, { props: { services: [] } }).body
    expect(html).toContain('Пока пусто.')
  })
})
