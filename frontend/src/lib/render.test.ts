import { describe, expect, it } from 'vitest'
import type { TemplateNode } from './api'
import { buildTree, insertText, renderNodes } from './render'

const text = (value: string): TemplateNode => ({ type: 'text', value })
const lf = (count = 1): TemplateNode => ({ type: 'line_feed', count })

describe('insertText', () => {
  it.each([
    [{ namespace: 'entity', name: 'name', case: 'pascal' }, 'EntityName'],
    [{ namespace: 'entity', name: 'name', case: 'camel' }, 'entityName'],
    [{ namespace: 'service', name: 'name', case: 'kebab' }, 'service-name'],
    [{ namespace: 'sql', name: 'name', case: 'snake' }, 'sql_name'],
    [{ namespace: 'entity', name: 'name_plural', case: 'pascal' }, 'EntityNamePlural'],
    [{ namespace: 'attribute', name: 'primary_key' }, 'Attribute➡PrimaryKey'],
  ])('%o → %s', (node, expected) => {
    expect(insertText({ type: 'insert', ...node })).toBe(expected)
  })
})

describe('renderNodes', () => {
  it('собирает вставки, ключи, условия и дочерние шаблоны', () => {
    const nodes: TemplateNode[] = [
      text('type'),
      text(' '),
      { type: 'insert', namespace: 'entity', name: 'name', case: 'pascal' },
      lf(),
      {
        type: 'template',
        entry: true,
        items: [
          text('\t'),
          { type: 'insert', namespace: 'attribute', name: 'primary_key', key: true, items: [text(',pk')] },
        ],
      },
      text('}'),
    ]

    expect(renderNodes(nodes)).toBe('type ▶EntityName◀\n⏩\t▶⬇Attribute➡PrimaryKey↔,pk◀⏪\n}')
  })

  it('собирает простой шаблон со вложенной вставкой', () => {
    const nodes: TemplateNode[] = [
      { type: 'template', items: [text(',default='), { type: 'insert', namespace: 'attribute', name: 'default', key: true }] },
    ]
    expect(renderNodes(nodes)).toBe('▶,default=▶⬇Attribute➡Default◀◀')
  })

  it('собирает имена путей в синтаксисе {…}', () => {
    expect(renderNodes([{ type: 'key' }, text('shared')], 'path')).toBe('{!}shared')
    expect(
      renderNodes([{ type: 'insert', namespace: 'service', name: 'name', key: true, case: 'kebab' }, text('-service')], 'path'),
    ).toBe('{!service-name}-service')
  })

  it('пропускает пустой блок импортов вместе с переводом строки', () => {
    expect(renderNodes([text('package x'), lf(2), { type: 'imports' }, lf(), text('func')])).toBe('package x\n\nfunc')
  })

  it('собирает однострочный импорт', () => {
    expect(renderNodes([text('package x'), lf(2), { type: 'imports', imports: [{ name: [text('fmt')] }] }, text('x')])).toBe(
      'package x\n\nimport "fmt"\n\nx',
    )
  })

  it('собирает блок импортов с дочерним шаблоном и алиасом', () => {
    const nodes: TemplateNode[] = [
      {
        type: 'imports',
        imports: [
          { name: [text('fmt')] },
          {
            entry: true,
            alias: [{ type: 'insert', namespace: 'entity', name: 'name', case: 'camel' }],
            name: [text('pkg/'), { type: 'insert', namespace: 'entity', name: 'name', case: 'kebab' }],
          },
        ],
      },
    ]
    expect(renderNodes(nodes)).toBe('import (\n\t"fmt"\n⏩\t▶entityName◀ "pkg/▶entity-name◀"⏪\n)')
  })
})

describe('buildTree', () => {
  it('строит пути и сортирует директории выше файлов', () => {
    const tree = buildTree([
      { name: [text('b.go')], is_dir: false, content: [text('x')] },
      { name: [text('a')], is_dir: true, children: [{ name: [text('c.go')], is_dir: false, content: [] }] },
    ])
    expect(tree.map((e) => e.path)).toEqual(['a', 'b.go'])
    expect(tree[0].children[0].path).toBe('a/c.go')
    expect(tree[1].content).toBe('x')
  })

  it('восстанавливает {!} по key_path', () => {
    const tree = buildTree([{ name: [text('shared')], key_path: true, is_dir: true, children: [] }])
    expect(tree[0].name).toBe('{!}shared')
  })
})
