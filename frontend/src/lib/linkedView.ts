import { ENTITY, FIELD, TEXT, type Entity } from './dictionary'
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
  service: string
}

export type RawNote = { text: string; causes: string[]; service: string }

const NAMED_KINDS: Entity[] = ['endpoint', 'dto', 'field', 'client', 'env']

function serviceShown(services: (string | undefined)[], current: string): boolean {
  const named = services.filter((s): s is string => s !== undefined && s !== '')
  return new Set(named).size > 1 || named.some((s) => s !== current)
}

function cellsOf(l: RawLink, service: string | null): LinkCell[] {
  const value = (text: string) => (l.new_name ? TEXT.renamed(text, l.new_name) : text)
  const prefix: LinkCell[] = service === null ? [] : [{ caption: ENTITY.service.one, value: service }]
  const dot = l.text.lastIndexOf('.')
  if (l.kind === 'table') {
    const table = { caption: ENTITY.entity.one, value: l.text }
    return [...prefix, ...(l.new_name ? [table, { caption: FIELD.name, value: value(l.text) }] : [table])]
  }
  if (l.kind === 'column' && dot >= 0) {
    return [
      ...prefix,
      { caption: ENTITY.entity.one, value: l.text.slice(0, dot) },
      { caption: ENTITY.column.one, value: value(l.text.slice(dot + 1)) },
    ].filter((c) => c.value !== '')
  }
  const caption = NAMED_KINDS.find((k) => k === l.kind)
  return [...prefix, { caption: caption ? ENTITY[caption].one : '', value: value(l.text) }]
}

export function linkViews(links: RawLink[], current = ''): LinkView[] {
  const shown = serviceShown(links.map((l) => l.service), current)
  return links.map((l) => ({
    id: l.id,
    text: l.text,
    cells: cellsOf(l, shown && l.service ? l.service : null),
    marks: [l.m2m ? TEXT.m2mMark : '', l.draft ? TEXT.draftMark : ''].filter((m) => m !== ''),
    kind: l.kind,
    actions: l.actions,
    default: l.default,
    causes: l.causes,
    owner: l.owner ?? null,
    usedBy: l.used_by ?? [],
  }))
}

export function noteViews(notes: RawNote[], group: NoteGroup, current = ''): NoteView[] {
  const shown = serviceShown(notes.map((n) => n.service), current)
  return notes.map((n, i) => {
    const label = shown && n.service ? TEXT.captioned(ENTITY.service.one, n.service) : ''
    return { key: `${group}:${i}`, group, text: label ? `${label}, ${n.text}` : n.text, causes: n.causes }
  })
}
