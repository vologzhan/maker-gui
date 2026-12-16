import type { TreeService } from '../../api/response/tree'
import type { SelectGroup } from '../ui/selectGroup'
import { savedNodeName } from '../savedName'
import { flatten, type TreeNode } from '../tree'

export interface EkSource {
  service: string
  tables: string[]
}

export function ekValue(service: string, table: string): string {
  return table === '' ? '' : `${service}|${table}`
}

export function parseEkValue(value: string): { service: string; table: string } {
  const at = value.indexOf('|')
  if (at < 0) return { service: '', table: '' }
  return { service: value.slice(0, at), table: value.slice(at + 1) }
}

export function ekSources(roots: TreeNode[], self: TreeNode | null): EkSource[] {
  const own = self ? savedNodeName(self) : null
  return flatten(roots)
    .filter((n) => n.kind === 'service' && !n.draft && n.data !== null && !(n.data as TreeService).fixed && savedNodeName(n) !== own)
    .map((s) => ({
      service: savedNodeName(s),
      tables: flatten(s.children).filter((n) => n.kind === 'entity' && !n.draft).map(savedNodeName),
    }))
    .filter((s) => s.tables.length > 0)
}

export function ekGroups(sources: EkSource[], value: string): SelectGroup[] {
  const groups: SelectGroup[] = sources.map((s) => ({
    key: s.service,
    label: s.service,
    options: s.tables.map((t) => ({ value: ekValue(s.service, t), label: t })),
  }))
  if (value === '' || groups.some((g) => g.options.some((o) => o.value === value))) return groups
  const { service, table } = parseEkValue(value)
  const option = { value, label: table }
  const group = groups.find((g) => g.key === service)
  if (group) group.options.push(option)
  else groups.push({ key: service, label: service, options: [option] })
  return groups
}
