import { describe, expect, it } from 'vitest'
import { highlightTemplate, languageFor, markTemplates, splitPathName } from './highlight'

describe('languageFor', () => {
  it.each([
    ['{!service-name}-service/http/main.go.t', 'go'],
    ['migrations/{sql_name}.up.sql.t', 'sql'],
    ['docker-compose.yaml.t', 'yaml'],
    ['Makefile.t', 'makefile'],
    ['README.md.t', 'markdown'],
    ['.env.example.t', 'ini'],
    ['.env.t', 'ini'],
    ['go.mod.t', 'plaintext'],
    ['.gitignore.t', 'plaintext'],
  ])('%s → %s', (path, lang) => {
    expect(languageFor(path)).toBe(lang)
  })
})

describe('markTemplates', () => {
  it('размечает простую вставку', () => {
    expect(markTemplates('type ▶EntityName◀ struct')).toBe(
      'type <span class="mk-tpl">▶</span><span class="mk-name">EntityName</span><span class="mk-tpl">◀</span> struct',
    )
  })

  it('размечает ключ, namespace, условие и литерал внутри шаблона', () => {
    expect(markTemplates('▶⬇Attribute➡PrimaryKey↔,pk◀')).toBe(
      '<span class="mk-tpl">▶</span>' +
        '<span class="mk-key">⬇</span>' +
        '<span class="mk-ns">Attribute</span>' +
        '<span class="mk-sep">➡</span>' +
        '<span class="mk-name">PrimaryKey</span>' +
        '<span class="mk-cond">↔</span>' +
        '<span class="mk-in">,pk</span>' +
        '<span class="mk-tpl">◀</span>',
    )
  })

  it('не трогает теги и корректно вкладывает span-ы в span-ы hljs', () => {
    const html = markTemplates('<span class="hljs-string">"table:▶Name◀"</span>')
    expect(html).toBe(
      '<span class="hljs-string">"table:<span class="mk-tpl">▶</span><span class="mk-name">Name</span><span class="mk-tpl">◀</span>"</span>',
    )
  })

  it('помечает содержимое дочернего шаблона', () => {
    expect(markTemplates('a⏩b⏪c')).toBe(
      'a<span class="mk-child-mark mk-child">⏩</span><span class="mk-child">b</span><span class="mk-child-mark mk-child">⏪</span>c',
    )
  })

  it('учитывает вложенные шаблоны', () => {
    const html = markTemplates('▶,d=▶X◀◀!')
    expect(html).toContain('<span class="mk-in">,d=</span>')
    expect(html.endsWith('<span class="mk-tpl">◀</span>!')).toBe(true)
  })
})

describe('highlightTemplate', () => {
  it('экранирует HTML в plaintext', () => {
    expect(highlightTemplate('<a>&', 'x.gitignore.t')).toBe('&lt;a&gt;&amp;')
  })

  it('подсвечивает Go и шаблоны вместе', () => {
    const html = highlightTemplate('package ▶entity_name◀\n', 'model.go.t')
    expect(html).toContain('hljs-keyword')
    expect(html).toContain('<span class="mk-name">entity_name</span>')
  })
})

describe('splitPathName', () => {
  it('разбирает шаблонное имя', () => {
    expect(splitPathName('{!service-name}-service')).toEqual([
      { text: '{', kind: 'brace' },
      { text: '!', kind: 'key' },
      { text: 'service-name', kind: 'name' },
      { text: '}', kind: 'brace' },
      { text: '-service', kind: 'text' },
    ])
  })

  it('оставляет обычное имя как есть', () => {
    expect(splitPathName('main.go.t')).toEqual([{ text: 'main.go.t', kind: 'text' }])
  })
})
