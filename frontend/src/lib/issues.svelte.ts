import { getContext, setContext } from 'svelte'
import { SvelteSet } from 'svelte/reactivity'
import { issueMap, type Issue } from './issues'
import { treeStore } from './state.svelte'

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

class TreeIssues {
  readonly map = $derived(issueMap(treeStore.roots, (key) => liveErrors.has(key)))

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
