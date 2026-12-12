import { TEXT, noun } from './dictionary'
import type { AttributeChange } from './panel/requests'
import type { TreeAttribute } from '../api/response/tree'

export type WriteDialog = {
  title: string
  text: string
  warning?: string
  confirmLabel: string
  confirmVariant?: 'primary' | 'danger'
}

export type WriteInfo = { pk_name?: string; pk_type?: string; recreated?: number; not_null?: boolean }

export function renameTableDialog(from: string, to: string): WriteDialog {
  return { title: TEXT.renameTitle(noun('entity'), from, to), text: TEXT.namesFollow, confirmLabel: TEXT.rename }
}

export function linkTableDialog(from: string, to: string): WriteDialog {
  if (from !== to) return renameTableDialog(from, to)
  return { title: TEXT.m2mChangeTitle(from), text: TEXT.namesFollow, confirmLabel: TEXT.change }
}

export function disablePkDialog(table: string, linkColumns: string[]): WriteDialog {
  const text = linkColumns.length === 2 ? TEXT.compositeKey(linkColumns[0], linkColumns[1]) : TEXT.namesFollow
  return { title: TEXT.disablePkConfirm(table), text, confirmLabel: TEXT.disablePk, confirmVariant: 'danger' }
}

function pkWarning(info: WriteInfo): string {
  if (!info.recreated) return ''
  const text = TEXT.pkRecreated(info.recreated)
  return info.not_null ? `${text} ${TEXT.migrationMayFail}` : text
}

function pkDialog(table: string, a: TreeAttribute, type: string, info: WriteInfo): WriteDialog {
  const text = TEXT.renamed(`${a.name_db} ${a.type}`, `${info.pk_name ?? a.name_db} ${info.pk_type ?? type}`)
  return { title: TEXT.changePkTitle(table), text, warning: pkWarning(info), confirmLabel: TEXT.change }
}

export function attributeDialog(table: string, linkColumns: string[], a: TreeAttribute, change: AttributeChange, info: WriteInfo): WriteDialog {
  if (change.primary_key === false) return disablePkDialog(table, linkColumns)
  const type = change.type ?? a.type
  if (change.primary_key === true || (a.pk_row && type !== a.type)) return pkDialog(table, a, type, info)
  const name = change.name_db ?? a.name_db
  if (name !== a.name_db) return { title: TEXT.renameTitle(noun('column'), a.name_db, name), text: TEXT.namesFollow, confirmLabel: TEXT.rename }
  return { title: TEXT.changeColumnTitle(a.name_db), text: '', confirmLabel: TEXT.change }
}
