import { FIELD, TEXT, noun } from './dictionary'
import { savedName, type Named } from './savedName'
import type { AttributeChange } from './panel/requests'
import type { TreeAttribute } from '../api/response/tree'

export type WriteDialog = {
  title: string
  text: string
  warning?: string
  confirmLabel: string
}

export type WriteInfo = { pk_name?: string; pk_type?: string; recreated?: number; not_null?: boolean }

export function renameTableDialog(table: Named, to: string): WriteDialog {
  return { title: TEXT.renameTitle(noun('entity'), savedName(table), to), text: '', confirmLabel: TEXT.rename }
}

export function linkTableDialog(table: Named, to: string): WriteDialog {
  const from = savedName(table)
  if (from !== to) return renameTableDialog(table, to)
  return { title: TEXT.m2mChangeTitle(from), text: '', confirmLabel: TEXT.change }
}

function pkWarning(info: WriteInfo): string {
  if (!info.recreated) return ''
  const text = TEXT.pkRecreated
  return info.not_null ? `${text}\n${TEXT.migrationMayFail}` : text
}

function pkDialog(table: Named, from: { name: string; type: string }, to: { name: string; type: string }, info: WriteInfo): WriteDialog {
  const typeLine = TEXT.captioned(FIELD.type, TEXT.renamed(from.type, info.pk_type ?? to.type))
  const text = from.name === to.name ? typeLine : `${typeLine}, ${TEXT.captioned(FIELD.name, TEXT.renamed(from.name, to.name))}`
  return { title: TEXT.changePkTitle(savedName(table)), text, warning: pkWarning(info), confirmLabel: TEXT.change }
}

export function attributeDialog(table: Named, a: TreeAttribute, change: AttributeChange, info: WriteInfo): WriteDialog {
  const from = { name: savedName(a), type: a.saved_type || a.type }
  const to = { name: change.name_db ?? a.name_db, type: change.type ?? a.type }
  if (a.pk_row && to.type !== from.type) return pkDialog(table, from, to, info)
  if (to.name !== from.name) return { title: TEXT.renameTitle(noun('column'), from.name, to.name), text: '', confirmLabel: TEXT.rename }
  return { title: TEXT.changeColumnTitle(from.name), text: '', confirmLabel: TEXT.change }
}
