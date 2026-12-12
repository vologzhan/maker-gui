import { TEXT, noun } from './dictionary'
import type { AttributeChange } from './panel/requests'
import type { TreeAttribute } from '../api/response/tree'

export type WriteDialog = {
  title: string
  text: string
  warning?: string
  confirmLabel: string
}

export type WriteInfo = { pk_name?: string; pk_type?: string; recreated?: number; not_null?: boolean }

export function renameTableDialog(from: string, to: string): WriteDialog {
  return { title: TEXT.renameTitle(noun('entity'), from, to), text: TEXT.namesFollow, confirmLabel: TEXT.rename }
}

export function linkTableDialog(from: string, to: string): WriteDialog {
  if (from !== to) return renameTableDialog(from, to)
  return { title: TEXT.m2mChangeTitle(from), text: TEXT.namesFollow, confirmLabel: TEXT.change }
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

export function attributeDialog(table: string, a: TreeAttribute, change: AttributeChange, info: WriteInfo): WriteDialog {
  const type = change.type ?? a.type
  if (a.pk_row && type !== a.type) return pkDialog(table, a, type, info)
  const name = change.name_db ?? a.name_db
  if (name !== a.name_db) return { title: TEXT.renameTitle(noun('column'), a.name_db, name), text: TEXT.namesFollow, confirmLabel: TEXT.rename }
  return { title: TEXT.changeColumnTitle(a.name_db), text: '', confirmLabel: TEXT.change }
}
