import { getContext, setContext } from 'svelte'
import { SvelteSet } from 'svelte/reactivity'
import type { TreeService } from '../api/response/tree'
import { composeStore } from './compose.svelte'
import { issueMap, type Issue } from './issues'
import { migrationErrors } from './migrationErrors.svelte'
import { dockerStatus } from './panel/compose'
import { treeStore } from './state.svelte'
import type { TreeNode } from './tree'

const NODE_KEY = Symbol('issue-node')

class LiveErrors {
  private fields = new Map<number, string>()
  private nodes = new SvelteSet<string>()

  has(key: string): boolean {
    return this.nodes.has(key)
  }

  set(key: string, field: number, on: boolean): void {
    if (on) this.fields.set(field, key)
    else this.fields.delete(field)
    const active = [...this.fields.values()].includes(key)
    if (active && !this.nodes.has(key)) this.nodes.add(key)
    if (!active && this.nodes.has(key)) this.nodes.delete(key)
  }
}

export const liveErrors = new LiveErrors()

function serviceFailed(node: TreeNode): boolean {
  if (migrationErrors[node.id] !== undefined) return true
  return (node.data as TreeService).has_docker && dockerStatus(composeStore.of(node.id))?.tone === 'error'
}

function externalIssue(node: TreeNode): Issue {
  if (liveErrors.has(node.key)) return 'error'
  return node.kind === 'service' && serviceFailed(node) ? 'error' : null
}

class TreeIssues {
  readonly map = $derived(issueMap(treeStore.roots, externalIssue))

  of(key: string): Issue {
    return this.map.get(key) ?? null
  }
}

export const treeIssues = new TreeIssues()

let nextField = 0

export function newFieldId(): number {
  return nextField++
}

export function setIssueNode(key: string): void {
  setContext(NODE_KEY, key)
}

export function issueNode(): string | undefined {
  return getContext<string | undefined>(NODE_KEY)
}
