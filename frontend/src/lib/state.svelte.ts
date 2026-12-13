import { tree as treeApi } from '../api/controller/tree'
import type { TreeGet } from '../api/response/tree'
import { ListOrder } from './listOrder'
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
  }
}

function currentHash(): string {
  return typeof location === 'undefined' ? '' : location.hash
}

function replaceHash(path: string[]): void {
  if (typeof location === 'undefined' || typeof history === 'undefined') return
  const hash = hashFromPath(path)
  if (location.hash !== hash) history.replaceState(history.state, '', hash || location.pathname + location.search)
}

export class TreeStore {
  roots = $state.raw<TreeNode[]>([])
  templates = $state.raw<string[]>([])
  fieldTypes = $state.raw<string[]>([])
  columnTypes = $state.raw<string[]>([])
  selected = $state.raw<TreeNode | null>(null)
  expanded = $state<Record<string, boolean>>(readExpanded())

  private data: TreeGet | null = null
  private order = new ListOrder()
  private lastPath: string[] = resolveLegacyPath(pathFromHash(currentHash()))

  async reload(): Promise<void> {
    const data = await treeApi.get({})
    this.data = data
    this.roots = buildTree(this.order.apply(data))
    this.templates = data.templates
    this.fieldTypes = data.field_types
    this.columnTypes = data.column_types
    const first = this.selected === null
    const prev = { key: this.selected?.key ?? null, path: this.selected?.path ?? resolveLegacyPath(this.lastPath) }
    const found = resolveSelection(this.roots, prev)
    this.selected = found && found.key !== prev.key ? this.enter(found) : found
    if (!this.selected) return
    this.lastPath = this.selected.path
    replaceHash(this.lastPath)
    if (first) this.reveal(this.selected)
  }

  select(target: TreeNode | null): void {
    const node = target && target.key !== this.selected?.key ? this.enter(target) : target
    this.selected = node
    if (node) this.reveal(node)
    this.lastPath = node?.path ?? []
    const hash = hashFromPath(this.lastPath)
    if (typeof location !== 'undefined' && location.hash !== hash) location.hash = hash
  }

  onHashChange(): void {
    const path = resolveLegacyPath(pathFromHash(currentHash()))
    if (samePath(path, this.selected?.path ?? [])) return
    const node = flatten(this.roots).find((n) => samePath(n.path, path)) ?? null
    this.select(node)
  }

  isExpanded(node: TreeNode): boolean {
    const value = this.expanded[JSON.stringify(node.path)]
    return node.kind === 'services' ? value !== false : value === true
  }

  private enter(node: TreeNode): TreeNode {
    if (!this.data) return node
    this.order.forget(node)
    this.roots = buildTree(this.order.apply(this.data))
    return flatten(this.roots).find((n) => n.key === node.key) ?? node
  }

  private reveal(node: TreeNode): void {
    const hidden: TreeNode[] = []
    for (let n: TreeNode | null = node; n; n = n.parent) if (n.children.length > 0 && !this.isExpanded(n)) hidden.push(n)
    if (hidden.length === 0) return
    const next = { ...this.expanded }
    for (const n of hidden) next[JSON.stringify(n.path)] = true
    this.expanded = next
    writeExpanded(next)
  }

  toggle(node: TreeNode): void {
    const key = JSON.stringify(node.path)
    const next = { ...this.expanded, [key]: !this.isExpanded(node) }
    if (!next[key]) for (const child of flatten(node.children)) delete next[JSON.stringify(child.path)]
    this.expanded = next
    writeExpanded(next)
  }
}

export const treeStore = new TreeStore()
