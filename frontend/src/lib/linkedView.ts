import { ENTITY, FIELD, TEXT } from './dictionary'
import type { LinkCell, LinkView } from './ui/ChoiceList.svelte'
import type { NoteGroup, NoteView } from './linkedRows'

export type RawLink = {
  id: string
  text: string
  new_name?: string
  kind: string
  actions: string[]
  default: string
  causes: string[]
  owner?: string | null
  m2m?: boolean
  draft: boolean
  used_by?: string[]
}

export type RawNote = { text: string; causes: string[] }

function cellsOf(l: RawLink): LinkCell[] {
  const value = (text: string) => (l.new_name ? TEXT.renamed(text, l.new_name) : text)
  const dot = l.text.lastIndexOf('.')
  if (l.kind === 'table') {
    const table = { caption: ENTITY.entity.one, value: l.text }
    return l.new_name ? [table, { caption: FIELD.name, value: value(l.text) }] : [table]
  }
  if (l.kind !== 'column' || dot < 0) return [{ caption: '', value: value(l.text) }]

  return [
    { caption: ENTITY.entity.one, value: l.text.slice(0, dot) },
    { caption: ENTITY.column.one, value: value(l.text.slice(dot + 1)) },
  ].filter((c) => c.value !== '')
}

export function linkViews(links: RawLink[]): LinkView[] {
  return links.map((l) => ({
    id: l.id,
    text: l.text,
    cells: cellsOf(l),
    marks: [l.m2m ? TEXT.m2mMark : '', l.draft ? TEXT.draftMark : ''].filter((m) => m !== ''),
    kind: l.kind,
    actions: l.actions,
    default: l.default,
    causes: l.causes,
    owner: l.owner ?? null,
    usedBy: l.used_by ?? [],
  }))
}

export function noteViews(notes: RawNote[], group: NoteGroup): NoteView[] {
  return notes.map((n, i) => ({ key: `${group}:${i}`, group, text: n.text, causes: n.causes }))
}
