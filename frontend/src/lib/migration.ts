import { service } from '../api/controller/service'
import type { TreeMigration, TreeService } from '../api/response/tree'
import { notify, notifyError } from './toasts.svelte'
import { setMigrationError } from './migrationErrors.svelte'
import { treeStore } from './state.svelte'
import type { TreeNode } from './tree'

/** Сервис, которому принадлежит узел (сам узел, если это сервис). */
export function serviceNodeOf(node: TreeNode): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== 'service') n = n.parent
  return n
}

/** Текущая миграция сервиса узла (FAQ 20–21): у endpoint — миграция его сервиса. */
export function migrationOf(node: TreeNode): TreeMigration | null {
  const s = serviceNodeOf(node)
  return (s?.data as TreeService | null)?.migration ?? null
}

/**
 * Применение миграций сервиса (`make migrate-up`); вывод ошибки — в плашке сервиса (FAQ 21, 27).
 * Из меню дерева (`fromMenu`) выбран может быть узел другого сервиса: результат дублируется тостом.
 * Возвращает true при успешном применении.
 */
export async function applyMigration(serviceNode: TreeNode, fromMenu = false): Promise<boolean> {
  const id = serviceNode.id
  setMigrationError(id, null)
  try {
    await service.migrate({ id })
  } catch (error) {
    setMigrationError(id, error instanceof Error ? error.message : String(error))
    if (fromMenu) notifyError(error)
    return false
  }
  if (fromMenu) notify(`Миграции сервиса ${serviceNode.name} применены`)
  try {
    await treeStore.reload()
  } catch (error) {
    notifyError(error)
  }
  return true
}
