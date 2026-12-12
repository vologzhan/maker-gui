import { TEXT } from './dictionary'
import type { LinkView } from './ui/ChoiceList.svelte'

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
}

export function linkViews(links: RawLink[]): LinkView[] {
  return links.map((l) => ({
    id: l.id,
    text: l.text,
    label: l.new_name ? TEXT.renamed(l.text, l.new_name) : l.text,
    marks: [l.m2m ? TEXT.m2mMark : '', l.draft ? TEXT.draftMark : ''].filter((m) => m !== ''),
    kind: l.kind,
    actions: l.actions,
    default: l.default,
    causes: l.causes,
    owner: l.owner ?? null,
  }))
}
