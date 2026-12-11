import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeRelation } from '../api/response/tree'
import { m2mRowState } from './panel/m2mRow'
import type { TreeNode } from './tree'

export type Issue = 'error' | 'warning' | null

export function worst(a: Issue, b: Issue): Issue {
  if (a === 'error' || b === 'error') return 'error'
  if (a === 'warning' || b === 'warning') return 'warning'
  return null
}

const broken = (item: TreeAttribute | TreeField) => item.missing.length > 0 || item.error !== ''
const relationIssue = (r: TreeRelation): Issue => (r.missing.length > 0 ? 'error' : r.warn !== '' ? 'warning' : null)

function entityIssue(e: TreeEntity): Issue {
  if (e.name === '' || e.attributes.some(broken)) return 'error'
  if (e.m2m && m2mRowState(e).selects.some((s) => s.empty)) return 'error'
  return e.relations.map(relationIssue).reduce(worst, null)
}

function controllerIssue(c: TreeController): Issue {
  return c.name === '' || c.path === '' || c.dtos.some((d) => d.fields.some(broken)) ? 'error' : null
}

function endpointIssue(ep: TreeEndpoint): Issue {
  return ep.name === '' || ep.missing.length > 0 || [...ep.request, ...ep.response].some(broken) ? 'error' : null
}

export function ownIssue(node: TreeNode): Issue {
  if (node.kind === 'entity') return entityIssue(node.data as TreeEntity)
  if (node.kind === 'controller') return controllerIssue(node.data as TreeController)
  if (node.kind === 'endpoint') return endpointIssue(node.data as TreeEndpoint)
  return null
}

export function nodeIssue(node: TreeNode, liveErrors: (key: string) => boolean = () => false): Issue {
  return issueMap([node], liveErrors).get(node.key) ?? null
}

export function issueMap(roots: TreeNode[], liveErrors: (key: string) => boolean = () => false): Map<string, Issue> {
  const map = new Map<string, Issue>()
  const visit = (node: TreeNode): Issue => {
    let issue: Issue = liveErrors(node.key) ? 'error' : ownIssue(node)
    for (const child of node.children) issue = worst(issue, visit(child))
    map.set(node.key, issue)
    return issue
  }
  roots.forEach(visit)
  return map
}
