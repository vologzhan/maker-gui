import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import CreateDialog from './CreateDialog.svelte'
import type { NodeCreateKind } from './createDialog'
import type { TreeNode } from './tree'

function node(kind: TreeNode['kind'], name: string, children: TreeNode[] = [], draft = false): TreeNode {
  return { key: `${kind}:${name}`, kind, id: name, saved_name: '', name, path: [], menu: 'item', draft, errors: [], parent: null, children, data: null } as TreeNode
}

function html(kind: NodeCreateKind, anchor: TreeNode = node('controllers', 'Controllers')): string {
  return render(CreateDialog, { props: { request: { kind, anchor }, onclose: () => {} } }).body
}

const enabledCreate = /<button class="primary[^"]*"[^>]*>Create</

describe('CreateDialog (TASK 3, №4, №16, №18)', () => {
  it('контроллер: имя и путь пустые, «Создать» доступна: пустые поля проверяет сервер (FAQ 11)', () => {
    const body = html('controller')
    expect(body).toContain('aria-label="Add controller"')
    expect(body.match(/<input/g)).toHaveLength(2)
    expect(body).toContain('Path')
    expect(body).not.toContain('<select')
    expect(body).toMatch(enabledCreate)
  })

  it('endpoint: имя, метод (выбран GET) и путь', () => {
    const body = html('endpoint', node('controller', 'user'))
    expect(body.match(/<input/g)).toHaveLength(2)
    for (const method of ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']) expect(body).toContain(`<option value="${method}"`)
    expect(body).toMatch(/<option value="GET"[^>]*selected/)
    expect(body).toMatch(enabledCreate)
  })

  it('таблица: имя и галочка many-to-many, выборов таблиц нет, пока галочка снята', () => {
    const body = html('entity', node('entities', 'Tables', [node('entity', 'post')]))
    expect(body.match(/<input/g)).toHaveLength(2)
    expect(body).toMatch(/<input type="checkbox"(?![^>]*checked)[^>]*>(<!---->)?\s*<span>many-to-many<\/span>/)
    expect(body).not.toContain('<select')
    expect(body).not.toContain('Path')
  })
})

describe('CreateDialog: сервис (№20)', () => {
  it('имя и выбор шаблона по умолчанию — первый, «Создать» доступна без имени: ошибку вернёт сервер (FAQ 11)', () => {
    const body = render(CreateDialog, { props: { request: { kind: 'service', templates: ['go', 'other'] }, onclose: () => {} } }).body
    expect(body).toContain('aria-label="Add service"')
    expect(body.match(/<input/g)).toHaveLength(1)
    expect(body).toMatch(/<option value="go"[^>]*selected/)
    expect(body).toContain('<option value="other"')
    expect(body).toMatch(enabledCreate)
  })
})
