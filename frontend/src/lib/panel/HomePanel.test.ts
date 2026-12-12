import { listAddAt } from './listAddHtml'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeGet, TreeService } from '../../api/response/tree'
import { buildTree, type TreeNode } from '../tree'
import HomePanel from './HomePanel.svelte'

const svc = (over: Partial<TreeService>): TreeService => ({ draft: false, errors: [], has_migrations: false, has_docker: false, saved_name: '', migration: null,
  id: 'x', name: 'x', template: 'go', has_entities: false, has_controllers: false, has_fields: false, fixed: false,
  entities: [], controllers: [], ...over,
})

function roots(): TreeNode[] {
  const data: TreeGet = { templates: ['go'], field_types: [], column_types: [], services: [
    svc({ id: 'a', name: 'shop', template: 'go' }),
    svc({ id: 'm', name: 'maker-gui', template: 'maker', fixed: true }),
  ] }
  return buildTree(data)[0].children
}

describe('HomePanel: главная «Сервисы» (TASK 1; FAQ 2, 3, 4)', () => {
  it('«+ Сервис» внизу списка сервисов', () => {
    const html = render(HomePanel, { props: { services: roots() } }).body
    expect(listAddAt(html, 'Add service', 'Service')).toBeGreaterThan(html.lastIndexOf('</ul>'))
  })

  it('«↻ Перечитать с диска» под заголовком', () => {
    const html = render(HomePanel, { props: { services: roots() } }).body
    const at = (s: string) => html.indexOf(s)
    expect(at('↻ Reload from disk')).toBeGreaterThan(at('<h2>Services</h2>'))
  })

  it('у каждого сервиса имя и шаблон серым; корзина «Удалить сервис» только у нефиксированного', () => {
    const html = render(HomePanel, { props: { services: roots() } }).body
    expect(html).toContain('shop')
    expect(html).toContain('maker-gui')
    expect(html).toContain('>go<')
    expect(html).toContain('>maker<')
    expect(html.match(/aria-label="Delete service"/g)).toHaveLength(1)
  })

  it('без сервисов — подсказка «Пока пусто.»', () => {
    const html = render(HomePanel, { props: { services: [] } }).body
    expect(html).toContain('Nothing yet.')
  })
})
