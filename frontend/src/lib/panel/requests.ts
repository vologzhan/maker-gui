import { defaultFits } from './columnDefault'
import type { AttributeUpdate } from '../../api/request/attribute'
import type { ControllerUpdate } from '../../api/request/controller'
import type { ServiceUpdate } from '../../api/request/service'
import type { EndpointUpdate } from '../../api/request/endpoint'
import type { EntityUpdate } from '../../api/request/entity'
import type { FieldUpdate } from '../../api/request/field'
import type { RelationUpdate } from '../../api/request/relation'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeRelation, TreeService } from '../../api/response/tree'
import type { DtoSection } from '../tree'

export const HTTP_METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']

export function httpMethod(method: string): string {
  return method.toUpperCase()
}

export type AttributeChange = Partial<Omit<AttributeUpdate, 'id' | 'primary_key'>>

export function attributeUpdate(d: TreeAttribute, change: AttributeChange): AttributeUpdate {
  const type = change.type ?? d.type
  const pkTypeChanged = d.pk_row && type !== d.type
  const nullable = change.nullable ?? d.nullable
  return {
    id: d.id,
    name_db: change.name_db ?? d.name_db,
    type,
    length: type === 'string' ? (change.length ?? d.length) : 0,
    default: pkTypeChanged ? '' : (change.default ?? keptDefault(d, type, nullable, change)),
    fk_table: type === 'fk' ? (change.fk_table ?? d.fk_table) : '',
    ek_service: type === 'ek' ? (change.ek_service ?? d.ek_service) : '',
    ek_table: type === 'ek' ? (change.ek_table ?? d.ek_table) : '',
    nullable,
    primary_key: d.primary_key,
    unique: change.unique ?? d.unique,
    version: '',
    choices: [],
  }
}

function keptDefault(d: TreeAttribute, type: string, nullable: boolean, change: AttributeChange): string {
  if (type === d.type && nullable === d.nullable) return d.default
  return defaultFits(d.default, type, nullable, keptTargetType(d, change)) ? d.default : ''
}

function keptTargetType(d: TreeAttribute, change: AttributeChange): string {
  if (d.type === 'fk') return (change.fk_table ?? d.fk_table) === d.fk_table ? d.fk_type : ''
  if (d.type === 'ek') return (change.ek_service ?? d.ek_service) === d.ek_service && (change.ek_table ?? d.ek_table) === d.ek_table ? d.ek_type : ''
  return ''
}

export function entityUpdate(d: TreeEntity, change: { name?: string }): EntityUpdate {
  return { id: d.id, name: change.name ?? d.name, m2m: d.m2m, link_columns: [], link_tables: [], version: '', choices: [] }
}

export function serviceUpdate(d: TreeService, change: { name?: string; template?: string }): ServiceUpdate {
  return { id: d.id, name: change.name ?? d.name, template: change.template ?? d.template, version: '', choices: [] }
}

export function controllerUpdate(d: TreeController, change: { name?: string; path?: string }): ControllerUpdate {
  return { id: d.id, name: change.name ?? d.name, path: change.path ?? d.path, version: '', choices: [] }
}

export type EndpointChange = { name?: string; method?: string; path?: string; request_id?: string | null; response_id?: string | null }

function optionalId(change: string | null | undefined, current: string | null): string | undefined {
  return (change !== undefined ? change : current) ?? undefined
}

export function dtoChange(section: DtoSection, id: string): EndpointChange {
  const value = id === '' ? null : id
  return section === 'request' ? { request_id: value } : { response_id: value }
}

export function endpointUpdate(d: TreeEndpoint, change: EndpointChange): EndpointUpdate {
  return {
    id: d.id,
    name: change.name ?? d.name,
    method: change.method ?? httpMethod(d.method),
    path: change.path ?? d.path,
    request_id: optionalId(change.request_id, d.request_id),
    response_id: optionalId(change.response_id, d.response_id),
    version: '',
    choices: [],
  }
}

export type FieldChange = Partial<Omit<FieldUpdate, 'id' | 'dto_id'>> & { dto_id?: string }

export function fieldUpdate(d: TreeField, change: FieldChange): FieldUpdate {
  return {
    version: '',
    choices: [],
    id: d.id,
    name: change.name ?? d.name,
    type: change.type ?? d.type,
    array: change.array ?? d.array,
    optional: change.optional ?? d.optional,
    header: change.header ?? d.header,
    from_path: change.from_path ?? d.from_path,
    from_header: change.from_header ?? d.from_header,
    from_body: change.from_body ?? d.from_body,
    from_query: change.from_query ?? d.from_query,
    dto_id: optionalId(change.dto_id === '' ? null : change.dto_id, d.dto_id),
  }
}

export function relationUpdate(d: TreeRelation, name: string): RelationUpdate {
  return { id: d.id, name }
}
