import type * as request from '../api/request'
import type { TreeClient, TreeDto, TreeEndpoint, TreeField, TreeService } from '../api/response/tree'
import { endpointUpdate, httpMethod } from './panel/requests'
import { savedName } from './savedName'
import { flatten, type TreeNode } from './tree'
import { TEXT } from './dictionary'

export type ClientSource = { id: string; name: string }

export type Check = 'all' | 'some' | 'none'

export type ClientChange = Partial<Pick<request.ClientUpdate, 'name' | 'url' | 'timeout_ms' | 'retries'>>

export type FieldRow = { field: TreeField; checked: boolean; locked: boolean; nested: FieldRow[] }

export type DtoBlock = { dto: TreeDto; rows: FieldRow[] }

export function clientSources(roots: TreeNode[], service: TreeNode | null): ClientSource[] {
  const self = service?.data as TreeService | undefined
  const connected = new Set((self?.clients ?? []).map((c) => c.source_id))
  return flatten(roots)
    .filter((n) => {
      const data = n.data as TreeService | null
      return n.kind === 'service' && data !== null && !n.draft && !data.draft && !data.fixed && data.has_api && n.id !== service?.id && !connected.has(n.id)
    })
    .map((n) => ({ id: n.id, name: savedName(n.data as TreeService) }))
}

export function sourceService(roots: TreeNode[], sourceId: string | null): TreeService | undefined {
  if (sourceId === null) return undefined
  const node = flatten(roots).find((n) => n.kind === 'service' && n.id === sourceId)
  return node?.data as TreeService | undefined
}

export function checkOf(endpoints: TreeEndpoint[], selected: ReadonlySet<string>): Check {
  const picked = endpoints.filter((e) => selected.has(e.id)).length
  if (picked === 0) return 'none'
  return picked === endpoints.length ? 'all' : 'some'
}

export function controllerItems(endpoints: TreeEndpoint[], selected: boolean): request.ClientItem[] {
  return endpoints.filter((e) => !e.draft).map((e) => ({ id: e.id, selected }))
}

export function selectedEndpointIds(client: TreeClient): Set<string> {
  return new Set(client.endpoints.map((e) => e.source_id).filter((id): id is string => id !== null))
}

function selectedFieldIds(client: TreeClient): Set<string> {
  const files = [...client.requests, ...client.responses]
  return new Set(files.flatMap((f) => f.dtos.flatMap((d) => d.fields.map((x) => x.source_id))).filter((id): id is string => id !== null))
}

export function clientDtos(source: TreeService, client: TreeClient): DtoBlock[] {
  const picked = selectedEndpointIds(client)
  const used = new Set(
    source.controllers
      .flatMap((c) => c.endpoints)
      .filter((e) => !e.draft && picked.has(e.id))
      .flatMap((e) => [e.request_id, e.response_id])
      .filter((id): id is string => id !== null),
  )
  const all = new Map([...source.requests, ...source.responses].flatMap((f) => f.dtos.filter((d) => !d.draft)).map((d) => [d.id, d] as const))
  const fields = selectedFieldIds(client)

  const rowsOf = (dto: TreeDto, above: ReadonlySet<string>): FieldRow[] => {
    const path = new Set([...above, dto.id])
    return dto.fields
      .filter((f) => !f.draft)
      .map((field) => {
        const checked = field.from_path || fields.has(field.id)
        const inner = field.dto_id === null || path.has(field.dto_id) ? undefined : all.get(field.dto_id)
        return {
          field,
          checked,
          locked: field.from_path,
          nested: checked && inner ? rowsOf(inner, path) : [],
        }
      })
  }

  return [...source.requests, ...source.responses]
    .flatMap((f) => f.dtos)
    .filter((d) => !d.draft && used.has(d.id))
    .map((dto) => ({ dto, rows: rowsOf(dto, new Set()) }))
}

export function refreshButton(client: TreeClient): { visible: boolean; disabled: boolean } {
  return { visible: client.stale.length > 0, disabled: client.source_id === null }
}

export type EndpointSettings = { timeout_ms?: number; retries?: number }

export function clientEndpointOf(client: TreeClient, sourceId: string): TreeEndpoint | undefined {
  return client.endpoints.find((e) => e.source_id === sourceId)
}

export function retriesIgnored(method: string): boolean {
  return ['POST', 'PATCH'].includes(httpMethod(method))
}

export function optionalNumber(text: string): number | undefined {
  return text.trim() === '' ? undefined : Number(text)
}

const WHOLE = /^-?\d+$/

export function wholeNumberError(text: string, optional: boolean): string | null {
  const value = text.trim()
  if (value === '' && optional) return null
  return WHOLE.test(value) ? null : TEXT.notWholeNumber
}

export function endpointSettingsBody(method: TreeEndpoint, change: EndpointSettings): Omit<request.EndpointUpdate, 'version' | 'choices'> {
  return { ...endpointUpdate(method, {}), timeout_ms: method.timeout_ms ?? undefined, retries: method.retries ?? undefined, ...change }
}

export function clientBody(client: TreeClient, change: ClientChange): Omit<request.ClientUpdate, 'version' | 'choices'> {
  return { id: client.id, name: savedName(client), url: client.url, timeout_ms: client.timeout_ms, retries: client.retries, ...change }
}
