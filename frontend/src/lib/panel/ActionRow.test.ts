import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { TreeService } from '../../api/response/tree'
import { buildTree } from '../tree'
import { dockerGroup } from '../nodeActions'
import ActionRow from './ActionRow.svelte'

const svc: TreeService = { clients: [], has_clients: false, draft: false, errors: [], has_migrations: false, has_docker: true, saved_name: '', migration: null,
  id: 'go', name: 'shop', template: 'go', has_entities: false, has_api: false, requests: [], responses: [], fixed: false,
  entities: [], controllers: [] }

describe('блок Docker: строка кнопок (TASK 8, 13; FAQ 6, 7)', () => {
  it('три кнопки в порядке up -d, down, «↻ Обновить» — те же, что в контекстном меню', () => {
    const node = buildTree({ templates: [], field_types: [], column_types: [], services: [svc] })[0].children[0]
    const html = render(ActionRow, { props: { group: dockerGroup(node) } }).body
    const up = html.indexOf('docker compose up -d')
    const down = html.indexOf('docker compose down')
    const reload = html.indexOf('↻ Refresh')
    expect(up).toBeGreaterThan(-1)
    expect(down).toBeGreaterThan(up)
    expect(reload).toBeGreaterThan(down)
    expect(html.match(/<button/g)).toHaveLength(3)
    expect(html).not.toContain('disabled')
  })
})
