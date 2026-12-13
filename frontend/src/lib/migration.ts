import { savedNodeName } from './savedName'
import { TEXT } from './dictionary'
import { service } from '../api/controller/service'
import type { TreeMigration, TreeService } from '../api/response/tree'
import { notify, notifyError } from './toasts.svelte'
import { composeStore } from './compose.svelte'
import { migrationBusy, migrationErrors, setMigrationError } from './migrationErrors.svelte'
import { dockerStatus } from './panel/compose'
import { treeStore } from './state.svelte'
import type { TreeNode } from './tree'

export function serviceNodeOf(node: TreeNode): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== 'service') n = n.parent
  return n
}

export function migrationOf(node: TreeNode): TreeMigration | null {
  const s = serviceNodeOf(node)
  return (s?.data as TreeService | null)?.migration ?? null
}

export function migrationError(node: TreeNode): string | undefined {
  const s = serviceNodeOf(node)
  return s ? migrationErrors[s.id] : undefined
}

export async function applyMigration(serviceNode: TreeNode, fromMenu = false): Promise<boolean> {
  const id = serviceNode.id
  setMigrationError(id, null)
  migrationBusy[id] = true
  const hasDocker = (serviceNode.data as TreeService | null)?.has_docker === true
  const startsDocker = hasDocker && dockerStatus(composeStore.of(id))?.tone !== 'ok'
  try {
    await (startsDocker ? composeStore.whileStarting(id, () => service.migrate({ id })) : service.migrate({ id }))
  } catch (error) {
    setMigrationError(id, error instanceof Error ? error.message : String(error))
    if (fromMenu) notifyError(error)
    return false
  } finally {
    delete migrationBusy[id]
    if (hasDocker) void composeStore.load(id)
  }
  if (fromMenu) notify(TEXT.migrationsApplied(savedNodeName(serviceNode)))
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
  }
  return true
}
