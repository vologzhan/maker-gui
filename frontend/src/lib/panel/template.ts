import type { TreeService } from '../../api/response/tree'
import type { TreeNode } from '../tree'

export function templateLocked(node: TreeNode): boolean {
  return (node.data as TreeService).fixed || node.children.some((section) => section.children.length > 0)
}

export function templateNeedsConfirm(d: TreeService): boolean {
  return !d.draft || d.saved_name !== ''
}

export function templateOptions(templates: string[], current: string): string[] {
  return templates.includes(current) ? templates : [...templates, current]
}
