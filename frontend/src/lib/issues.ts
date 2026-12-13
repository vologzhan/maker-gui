import type { TreeController, TreeDto, TreeDtoFile, TreeEndpoint, TreeEntity, TreeRelation, TreeService } from '../api/response/tree'
import { m2mRowState } from './panel/m2mRow'
import type { TreeNode } from './tree'

export type Issue = 'error' | 'warning' | null

export function worst(a: Issue, b: Issue): Issue {
  if (a === 'error' || b === 'error') return 'error'
  if (a === 'warning' || b === 'warning') return 'warning'
  return null
}

const broken = (item: { errors: unknown[] }) => item.errors.length > 0
const relationIssue = (r: TreeRelation): Issue => (broken(r) ? 'error' : r.warn !== '' ? 'warning' : null)

function entityIssue(e: TreeEntity): Issue {
  if (e.name === '' || broken(e) || e.attributes.some(broken)) return 'error'
  if (e.m2m && m2mRowState(e).selects.some((s) => s.empty)) return 'error'
  return e.relations.map(relationIssue).reduce(worst, null)
}

function controllerIssue(c: TreeController): Issue {
  return c.name === '' || c.path === '' || broken(c) ? 'error' : null
}

function endpointIssue(ep: TreeEndpoint): Issue {
  return ep.name === '' || broken(ep) ? 'error' : null
}

function dtoFileIssue(f: TreeDtoFile): Issue {
  return f.name === '' || broken(f) ? 'error' : null
}

function dtoIssue(d: TreeDto): Issue {
  return d.name === '' || broken(d) || d.fields.some(broken) ? 'error' : null
}

export function ownIssue(node: TreeNode): Issue {
  if (node.kind === 'service') return broken(node.data as TreeService) ? 'error' : (node.data as TreeService).migration ? 'warning' : null
  if (node.kind === 'entity') return entityIssue(node.data as TreeEntity)
  if (node.kind === 'controller') return controllerIssue(node.data as TreeController)
  if (node.kind === 'endpoint') return endpointIssue(node.data as TreeEndpoint)
  if (node.kind === 'dtoFile') return dtoFileIssue(node.data as TreeDtoFile)
  if (node.kind === 'dto') return dtoIssue(node.data as TreeDto)
  return null
}

export type ExternalIssue = (node: TreeNode) => Issue

export function nodeIssue(node: TreeNode, external: ExternalIssue = () => null): Issue {
  return issueMap([node], external).get(node.key) ?? null
}

export function issueMap(roots: TreeNode[], external: ExternalIssue = () => null): Map<string, Issue> {
  const map = new Map<string, Issue>()
  const visit = (node: TreeNode): Issue => {
    let issue: Issue = worst(external(node), ownIssue(node))
    for (const child of node.children) issue = worst(issue, visit(child))
    map.set(node.key, issue)
    return issue
  }
  roots.forEach(visit)
  return map
}
