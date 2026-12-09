import type { TemplateFs, TemplateImport, TemplateNode } from './api'

/**
 * Сборка текста шаблона из узлов движка maker.
 *
 * Движок хранит имена вставок в snake_case, а исходный регистр — функцией
 * (`case`), поэтому текст восстанавливается в эквивалентном, но не всегда
 * побайтно совпадающем виде (например, у импортов Go теряются пустые строки).
 */

type Context = 'content' | 'path'

const words = (s: string) => s.split('_').filter(Boolean)
const cap = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : s)

const cases: Record<string, (snake: string) => string> = {
  camel: (s) => words(s).map((w, i) => (i ? cap(w) : w)).join(''),
  kebab: (s) => words(s).join('-'),
  pascal: (s) => words(s).map(cap).join(''),
  snake: (s) => words(s).join('_'),
  screamer_snake: (s) => words(s).join('_').toUpperCase(),
  sentence: (s) => cap(words(s).join(' ')),
}

/** Текст «головы» вставки без маркеров: `EntityName` или `Attribute➡PrimaryKey`. */
export function insertText(node: Extract<TemplateNode, { type: 'insert' }>): string {
  const ns = node.namespace ?? ''
  const name = node.name ?? ''

  if (node.case) {
    const apply = cases[node.case] ?? cases.snake
    return apply([ns, name].filter(Boolean).join('_'))
  }

  return [ns, name].filter(Boolean).map(cases.pascal).join('➡')
}

function renderImport(imp: TemplateImport): string {
  const alias = imp.alias?.length ? renderNodes(imp.alias) + ' ' : ''
  const spec = `${alias}"${renderNodes(imp.name)}"`

  return imp.entry ? `⏩\t${spec}⏪\n` : `\t${spec}\n`
}

export function renderNodes(nodes: TemplateNode[], ctx: Context = 'content'): string {
  const [start, end, key] = ctx === 'path' ? ['{', '}', '!'] : ['▶', '◀', '⬇']
  let out = ''

  for (let i = 0; i < nodes.length; i++) {
    const node = nodes[i]

    switch (node.type) {
      case 'text':
        out += node.value ?? ''
        break
      case 'line_feed':
        out += '\n'.repeat(node.count)
        break
      case 'key':
        out += start + key + end
        break
      case 'insert': {
        const cond = node.items?.length ? '↔' + renderNodes(node.items, ctx) : ''
        out += start + (node.key ? key : '') + insertText(node) + cond + end
        break
      }
      case 'template': {
        const inner = renderNodes(node.items ?? [], ctx)
        // у дочернего шаблона движок поглощает перевод строки после `⏪`
        out += node.entry ? `⏩${inner}⏪\n` : start + inner + end
        break
      }
      case 'imports': {
        const imports = node.imports ?? []
        if (imports.length === 0) {
          // движок вставляет пустой блок импортов и перевод строки за ним
          if (nodes[i + 1]?.type === 'line_feed') i++
          break
        }
        if (imports.length === 1 && !imports[0].entry) {
          // однострочный импорт: движок поглощает все переводы строки за ним,
          // ставим пустую строку, как gofmt
          out += `import "${renderNodes(imports[0].name)}"\n\n`
          break
        }
        out += 'import (\n' + imports.map(renderImport).join('') + ')'
        break
      }
    }
  }

  return out
}

export interface FileEntry {
  name: string
  path: string
  isDir: boolean
  children: FileEntry[]
  content: string
}

/** Дерево для интерфейса: имена и содержимое уже собраны в текст. */
export function buildTree(items: TemplateFs[], parent = ''): FileEntry[] {
  const entries = items.map((item): FileEntry => {
    const name = (item.key_path ? '{!}' : '') + renderNodes(item.name, 'path')
    const path = parent ? `${parent}/${name}` : name
    return {
      name,
      path,
      isDir: item.is_dir,
      children: item.is_dir ? buildTree(item.children ?? [], path) : [],
      content: item.is_dir ? '' : renderNodes(item.content ?? []),
    }
  })

  // директории выше файлов, внутри групп — по имени
  return entries.sort((a, b) => Number(b.isDir) - Number(a.isDir) || a.name.localeCompare(b.name))
}

export function indexFiles(entries: FileEntry[], out = new Map<string, FileEntry>()): Map<string, FileEntry> {
  for (const e of entries) {
    if (e.isDir) indexFiles(e.children, out)
    else out.set(e.path, e)
  }
  return out
}
