import hljs from 'highlight.js/lib/core'
import go from 'highlight.js/lib/languages/go'
import sql from 'highlight.js/lib/languages/sql'
import yaml from 'highlight.js/lib/languages/yaml'
import makefile from 'highlight.js/lib/languages/makefile'
import markdown from 'highlight.js/lib/languages/markdown'
import bash from 'highlight.js/lib/languages/bash'
import ini from 'highlight.js/lib/languages/ini'
import json from 'highlight.js/lib/languages/json'
import dockerfile from 'highlight.js/lib/languages/dockerfile'
import xml from 'highlight.js/lib/languages/xml'
import javascript from 'highlight.js/lib/languages/javascript'
import typescript from 'highlight.js/lib/languages/typescript'

hljs.registerLanguage('go', go)
hljs.registerLanguage('sql', sql)
hljs.registerLanguage('yaml', yaml)
hljs.registerLanguage('makefile', makefile)
hljs.registerLanguage('markdown', markdown)
hljs.registerLanguage('bash', bash)
hljs.registerLanguage('ini', ini)
hljs.registerLanguage('json', json)
hljs.registerLanguage('dockerfile', dockerfile)
hljs.registerLanguage('xml', xml)
hljs.registerLanguage('javascript', javascript)
hljs.registerLanguage('typescript', typescript)

export const PLAINTEXT = 'plaintext'

const byExtension: Record<string, string> = {
  go: 'go',
  sql: 'sql',
  yaml: 'yaml',
  yml: 'yaml',
  md: 'markdown',
  sh: 'bash',
  env: 'ini',
  example: 'ini', // .env.example
  ini: 'ini',
  toml: 'ini',
  json: 'json',
  html: 'xml',
  xml: 'xml',
  js: 'javascript',
  ts: 'typescript',
}

const byName: Record<string, string> = {
  makefile: 'makefile',
  dockerfile: 'dockerfile',
}

/** Имя файла шаблона без суффикса `.t`. */
export function stripTemplateSuffix(name: string): string {
  return name.endsWith('.t') ? name.slice(0, -2) : name
}

/** Язык подсветки по пути файла шаблона (`a/b/main.go.t` → `go`). */
export function languageFor(path: string): string {
  const name = stripTemplateSuffix(path.split('/').pop() ?? '').toLowerCase()

  if (byName[name]) return byName[name]

  const dot = name.lastIndexOf('.')
  if (dot === -1) return PLAINTEXT

  return byExtension[name.slice(dot + 1)] ?? PLAINTEXT
}

export function escapeHtml(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

const TPL_START = '▶'
const TPL_END = '◀'
const CHILD_START = '⏩'
const CHILD_END = '⏪'
const KEY = '⬇'
const SEPARATOR = '➡'
const CONDITION = '↔'

const NAME_CHAR = /[\p{L}\p{N}_-]/u

/**
 * Накладывает разметку синтаксиса maker поверх HTML, который выдал highlight.js.
 *
 * Обрабатывается только текст между тегами: маркеры шаблонов — не ASCII,
 * highlight.js их не трогает, а вложенность (`▶…◀`, `⏩…⏪`) считается по всему
 * документу, поэтому оборачивающие span-ы корректно вкладываются в span-ы hljs.
 */
export function markTemplates(html: string): string {
  let tplDepth = 0
  let childDepth = 0
  // сразу после `▶` идёт «голова» шаблона: [⬇][namespace➡]name[↔]
  let inHead = false
  let headName = ''

  const out: string[] = []
  let plain = ''

  const plainClass = () => {
    const cls: string[] = []
    if (childDepth > 0) cls.push('mk-child')
    if (tplDepth > 0) cls.push('mk-in')
    return cls.join(' ')
  }

  const flushPlain = () => {
    if (!plain) return
    const cls = plainClass()
    out.push(cls ? `<span class="${cls}">${plain}</span>` : plain)
    plain = ''
  }

  const emit = (cls: string, text: string) => {
    const wrap = childDepth > 0 ? ' mk-child' : ''
    out.push(`<span class="${cls}${wrap}">${text}</span>`)
  }

  const flushHeadName = (cls: string) => {
    if (headName) emit(cls, headName)
    headName = ''
  }

  const endHead = () => {
    flushHeadName('mk-name')
    inHead = false
  }

  for (const part of html.split(/(<[^>]*>)/)) {
    if (part.startsWith('<')) {
      flushPlain()
      if (inHead) flushHeadName('mk-name')
      out.push(part)
      continue
    }

    for (const ch of part) {
      if (inHead) {
        if (NAME_CHAR.test(ch)) {
          headName += ch
          continue
        }
        if (ch === KEY) {
          flushHeadName('mk-name')
          emit('mk-key', ch)
          continue
        }
        if (ch === SEPARATOR) {
          flushHeadName('mk-ns')
          emit('mk-sep', ch)
          continue
        }
        if (ch === CONDITION) {
          endHead()
          emit('mk-cond', ch)
          continue
        }
        endHead()
      }

      switch (ch) {
        case TPL_START:
          flushPlain()
          emit('mk-tpl', ch)
          tplDepth++
          inHead = true
          break
        case TPL_END:
          flushPlain()
          tplDepth = Math.max(0, tplDepth - 1)
          emit('mk-tpl', ch)
          break
        case CHILD_START:
          flushPlain()
          childDepth++
          emit('mk-child-mark', ch)
          break
        case CHILD_END:
          flushPlain()
          emit('mk-child-mark', ch)
          childDepth = Math.max(0, childDepth - 1)
          break
        default:
          plain += ch
      }
    }
    flushPlain()
  }

  if (inHead) endHead()
  flushPlain()

  return out.join('')
}

/** HTML с подсветкой языка файла и синтаксиса шаблонов maker. */
export function highlightTemplate(code: string, path: string): string {
  const language = languageFor(path)
  const html =
    language === PLAINTEXT ? escapeHtml(code) : hljs.highlight(code, { language, ignoreIllegals: true }).value

  return markTemplates(html)
}

export interface NamePart {
  text: string
  kind: 'text' | 'brace' | 'key' | 'name'
}

/** Разбор имени файла/папки: `{!service-name}-service` → части для подсветки. */
export function splitPathName(name: string): NamePart[] {
  const parts: NamePart[] = []
  const re = /\{(!?)([^}]*)\}/g
  let last = 0

  for (const m of name.matchAll(re)) {
    const index = m.index ?? 0
    if (index > last) parts.push({ text: name.slice(last, index), kind: 'text' })
    parts.push({ text: '{', kind: 'brace' })
    if (m[1]) parts.push({ text: '!', kind: 'key' })
    if (m[2]) parts.push({ text: m[2], kind: 'name' })
    parts.push({ text: '}', kind: 'brace' })
    last = index + m[0].length
  }

  if (last < name.length) parts.push({ text: name.slice(last), kind: 'text' })

  return parts
}
