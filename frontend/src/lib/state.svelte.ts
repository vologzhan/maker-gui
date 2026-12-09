import { tree as treeApi } from '../api/controller/tree'
import {
  buildTree,
  flatten,
  hashFromPath,
  pathFromHash,
  resolveLegacyPath,
  resolveSelection,
  samePath,
  type TreeNode,
} from './tree'

const EXPANDED_KEY = 'maker-gui:expanded'

/** Раскрытые узлы хранятся по пути из имён: переживают смену id и перезагрузку. */
function readExpanded(): Record<string, boolean> {
  try {
    const raw = localStorage.getItem(EXPANDED_KEY)
    return raw ? (JSON.parse(raw) as Record<string, boolean>) : {}
  } catch {
    return {}
  }
}

function writeExpanded(value: Record<string, boolean>): void {
  try {
    localStorage.setItem(EXPANDED_KEY, JSON.stringify(value))
  } catch {
    // localStorage недоступен — раскрытые не сохраняются
  }
}

function currentHash(): string {
  return typeof location === 'undefined' ? '' : location.hash
}

/** Состояние дерева: данные, выбор (в URL-хэше), раскрытые (в localStorage). */
export class TreeStore {
  roots = $state.raw<TreeNode[]>([])
  templates = $state.raw<string[]>([])
  /** Скалярные типы полей из бэкенда, в порядке показа (FAQ 8). */
  fieldTypes = $state.raw<string[]>([])
  /** Типы колонок таблиц из бэкенда (FAQ 8). */
  columnTypes = $state.raw<string[]>([])
  selected = $state.raw<TreeNode | null>(null)
  expanded = $state<Record<string, boolean>>(readExpanded())

  /** Путь последнего выбранного узла: нужен, если выбор сбросился, а дерево перечитывается. */
  private lastPath: string[] = resolveLegacyPath(pathFromHash(currentHash()))

  /** Перечитывает дерево и восстанавливает выбор (FAQ 23, 24). */
  async reload(): Promise<void> {
    const data = await treeApi.get({})
    this.roots = buildTree(data)
    this.templates = data.templates
    this.fieldTypes = data.field_types
    this.columnTypes = data.column_types
    const prev = { key: this.selected?.key ?? null, path: this.selected?.path ?? resolveLegacyPath(this.lastPath) }
    this.selected = resolveSelection(this.roots, prev)
    if (this.selected) this.lastPath = this.selected.path
  }

  select(node: TreeNode | null): void {
    this.selected = node
    this.lastPath = node?.path ?? []
    const hash = hashFromPath(this.lastPath)
    if (typeof location !== 'undefined' && location.hash !== hash) location.hash = hash
  }

  /** Выбор по хэшу URL (кнопка «назад», ручная правка адреса). */
  onHashChange(): void {
    const path = resolveLegacyPath(pathFromHash(currentHash()))
    if (samePath(path, this.selected?.path ?? [])) return
    const node = flatten(this.roots).find((n) => samePath(n.path, path)) ?? null
    this.select(node)
  }

  isExpanded(node: TreeNode): boolean {
    return this.expanded[JSON.stringify(node.path)] === true
  }

  /** Раскрывает узел и его предков, чтобы новый элемент был виден. */
  expandWithAncestors(node: TreeNode): void {
    const next = { ...this.expanded }
    for (let n: TreeNode | null = node; n; n = n.parent) next[JSON.stringify(n.path)] = true
    this.expanded = next
    writeExpanded(next)
  }

  toggle(node: TreeNode): void {
    const key = JSON.stringify(node.path)
    this.expanded = { ...this.expanded, [key]: !this.expanded[key] }
    writeExpanded(this.expanded)
  }
}

export const treeStore = new TreeStore()
