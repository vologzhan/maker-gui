import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import CreateDialog from './CreateDialog.svelte'
import type { NodeCreateKind } from './createDialog'
import type { TreeNode } from './tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, name, path: [], menu: 'item', draft, missing: [], parent: null, children, data: null } as TreeNode
}

function html(kind: NodeCreateKind, anchor: TreeNode = node('controllers', 'Контроллеры')): string {
  return render(CreateDialog, { props: { request: { kind, anchor }, onclose: () => {} } }).body
}

const disabledCreate = /<button class="primary[^"]*" disabled[^>]*>Создать</

describe('CreateDialog (TASK 3, №4, №16, №18)', () => {
  it('контроллер: имя и путь пустые, «Создать» недоступна', () => {
    const body = html('controller')
    expect(body).toContain('aria-label="Добавить контроллер"')
    expect(body.match(/<input/g)).toHaveLength(2)
    expect(body).toContain('Путь')
    expect(body).not.toContain('<select')
    expect(body).toMatch(disabledCreate)
  })

  it('endpoint: имя, метод (выбран GET) и путь', () => {
    const body = html('endpoint', node('controller', 'user'))
    expect(body.match(/<input/g)).toHaveLength(2)
    for (const method of ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']) expect(body).toContain(`<option value="${method}"`)
    expect(body).toMatch(/<option value="GET"[^>]*selected/)
    expect(body).toMatch(disabledCreate)
  })

  it('таблица: только имя', () => {
    const body = html('entity', node('entities', 'Таблицы'))
    expect(body.match(/<input/g)).toHaveLength(1)
    expect(body).not.toContain('Путь')
  })

  it('m2m: имя и два выбора из записанных таблиц раздела', () => {
    const anchor = node('entities', 'Таблицы', [node('entity', 'post'), node('entity', 'tag'), node('entity', 'draft_one', [], true)])
    const body = html('m2m', anchor)
    expect(body).toContain('aria-label="Связь many-to-many"')
    expect(body.match(/<input/g)).toHaveLength(1)
    expect(body.match(/<select/g)).toHaveLength(2)
    expect(body.match(/<option value="post"/g)).toHaveLength(2)
    expect(body).not.toContain('draft_one')
    expect(body).toMatch(disabledCreate)
  })
})

describe('CreateDialog: сервис (№20)', () => {
  it('имя и выбор шаблона по умолчанию — первый, «Создать» недоступна без имени', () => {
    const body = render(CreateDialog, { props: { request: { kind: 'service', templates: ['go', 'other'] }, onclose: () => {} } }).body
    expect(body).toContain('aria-label="Добавить сервис"')
    expect(body.match(/<input/g)).toHaveLength(1)
    expect(body).toMatch(/<option value="go"[^>]*selected/)
    expect(body).toContain('<option value="other"')
    expect(body).toMatch(disabledCreate)
  })
})
