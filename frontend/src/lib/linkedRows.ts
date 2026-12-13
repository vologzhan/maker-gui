import { actionTitle } from './dictionary'

export type LinkRow = {
  id: string
  text: string
  kind: string
  actions: string[]
  default: string
  causes: string[]
  owner: string | null
}

export type Choices = Record<string, string>

export type Shown<T extends LinkRow = LinkRow> = { row: T; depth: number; parent: string | null }

export type NoteGroup = 'emptied' | 'manual'

export type NoteView = { key: string; group: NoteGroup; text: string; causes: string[] }

const ORDER = ['unlink', 'delete', 'rename', 'keep']

export function actionOf(row: LinkRow, choices: Choices): string {
  return choices[row.id] ?? row.default
}

function firesRow(row: LinkRow | undefined, choices: Choices, visible: Set<string>): boolean {
  if (!row || !visible.has(row.id)) return false
  const action = actionOf(row, choices)

  return firesAction(action)
}

export function shownRows<T extends LinkRow>(links: T[], choices: Choices): Shown<T>[] {
  const byId = new Map(links.map((l) => [l.id, l]))
  const visible = new Set<string>()
  const fired = (id: string) => {
    const row = byId.get(id)

    return row === undefined || firesRow(row, choices, visible)
  }
  const causeFired = (l: T) => l.causes.some(fired)

  for (let changed = true; changed; ) {
    changed = false
    for (const l of links) {
      if (l.kind === 'table' && !visible.has(l.id) && causeFired(l)) {
        visible.add(l.id)
        changed = true
      }
    }
  }
  for (const l of links) {
    if (l.kind !== 'table' && causeFired(l) && (l.owner === null || !fired(l.owner))) visible.add(l.id)
  }

  const depth = new Map<string, number>()
  const parent = new Map<string, string>()
  const place = (l: T, under: string | undefined) => {
    if (under === undefined) {
      depth.set(l.id, 0)
      return
    }
    parent.set(l.id, under)
    depth.set(l.id, (depth.get(under) ?? 0) + 1)
  }
  for (let progress = true; progress; ) {
    progress = false
    for (const l of links) {
      if (!visible.has(l.id) || depth.has(l.id)) continue
      const byCause = l.causes.find((c) => depth.has(c) && firesRow(byId.get(c), choices, visible))
      const byOwner = l.owner !== null && depth.has(l.owner) ? l.owner : undefined
      const under = byCause ?? byOwner
      if (under !== undefined) {
        place(l, under)
        progress = true
      }
    }
    if (progress) continue
    for (const l of links) {
      const waits = l.causes.some((c) => byId.has(c) && visible.has(c)) || (l.owner !== null && visible.has(l.owner))
      if (visible.has(l.id) && !depth.has(l.id) && !waits) {
        place(l, undefined)
        progress = true
      }
    }
  }

  const out: Shown<T>[] = []
  const emit = (l: T) => {
    out.push({ row: l, depth: depth.get(l.id) ?? 0, parent: byId.get(parent.get(l.id) ?? '')?.text ?? null })
    for (const c of links) if (parent.get(c.id) === l.id) emit(c)
  }
  for (const l of links) if (depth.get(l.id) === 0) emit(l)

  return out
}

export function relevantNotes<T extends LinkRow>(notes: NoteView[], links: T[], choices: Choices): NoteView[] {
  const known = new Set(links.map((l) => l.id))
  const firing = new Set(shownRows(links, choices).filter((s) => firesAction(actionOf(s.row, choices))).map((s) => s.row.id))

  return notes.filter((n) => n.causes.some((c) => !known.has(c) || firing.has(c)))
}

function firesAction(action: string): boolean {
  return action === 'delete' || action === 'rename'
}

export function applyAll(links: LinkRow[], choices: Choices, action: string): Choices {
  const out = { ...choices }
  for (const l of links) if (l.actions.includes(action)) out[l.id] = action

  return out
}

export function setChoice(choices: Choices, id: string, action: string): Choices {
  return { ...choices, [id]: action }
}

export function requestBody(links: LinkRow[], choices: Choices): { id: string; action: string }[] {
  return shownRows(links, choices).map((s) => ({ id: s.row.id, action: actionOf(s.row, choices) }))
}

export function carryChoices(links: LinkRow[], choices: Choices): Choices {
  const out: Choices = {}
  for (const l of links) {
    const action = choices[l.id]
    if (action !== undefined && l.actions.includes(action)) out[l.id] = action
  }

  return out
}

export function summary(shown: Shown[], choices: Choices): string {
  const counts = new Map<string, number>()
  for (const s of shown) {
    const action = actionOf(s.row, choices)
    counts.set(action, (counts.get(action) ?? 0) + 1)
  }
  const actions = [...counts.keys()].sort((a, b) => rank(a) - rank(b))

  return actions.map((a) => `${counts.get(a)} ${actionTitle(a).toLowerCase()}`).join(', ')
}

function rank(action: string): number {
  const i = ORDER.indexOf(action)

  return i < 0 ? ORDER.length : i
}

export function columnsOf(links: LinkRow[]): string[] {
  const present = new Set(links.flatMap((l) => l.actions))
  return ORDER.filter((a) => present.has(a))
}
