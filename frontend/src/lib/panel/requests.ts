import { defaultFits } from './columnDefault'
import type { AttributeUpdate } from '../../api/request/attribute'
import type { ControllerUpdate } from '../../api/request/controller'
import type { ServiceUpdate } from '../../api/request/service'
import type { EndpointUpdate } from '../../api/request/endpoint'
import type { EntityUpdate } from '../../api/request/entity'
import type { FieldUpdate } from '../../api/request/field'
import type { RelationUpdate } from '../../api/request/relation'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeRelation, TreeService } from '../../api/response/tree'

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
    default: pkTypeChanged ? '' : (change.default ?? keptDefault(d, type, nullable, change.fk_table)),
    fk_table: type === 'fk' ? (change.fk_table ?? d.fk_table) : '',
    nullable,
    primary_key: d.primary_key,
    unique: change.unique ?? d.unique,
    version: '',
    choices: [],
  }
}

function keptDefault(d: TreeAttribute, type: string, nullable: boolean, fkTable?: string): string {
  if (type === d.type && nullable === d.nullable) return d.default
  const sameTarget = d.type === 'fk' && (fkTable ?? d.fk_table) === d.fk_table
  return defaultFits(d.default, type, nullable, sameTarget ? d.fk_type : '') ? d.default : ''
}

export function entityUpdate(d: TreeEntity, change: { name?: string }): EntityUpdate {
  return { id: d.id, name: change.name ?? d.name, m2m: d.m2m, link_columns: [], link_tables: [], version: '', choices: [] }
}

export function serviceUpdate(d: TreeService, change: { name?: string; template?: string }): ServiceUpdate {
  return { id: d.id, name: change.name ?? d.name, template: change.template ?? d.template }
}

export function controllerUpdate(d: TreeController, change: { name?: string; path?: string }): ControllerUpdate {
  return { id: d.id, name: change.name ?? d.name, path: change.path ?? d.path }
}

export function endpointUpdate(d: TreeEndpoint, change: { name?: string; method?: string; path?: string }): EndpointUpdate {
  return { id: d.id, name: change.name ?? d.name, method: change.method ?? httpMethod(d.method), path: change.path ?? d.path }
}

export type FieldChange = Partial<Omit<FieldUpdate, 'id'>>

export function fieldUpdate(d: TreeField, change: FieldChange): FieldUpdate {
  return {
    id: d.id,
    name: change.name ?? d.name,
    type: change.type ?? d.type,
    array: change.array ?? d.array,
    optional: change.optional ?? d.optional,
    source: change.source ?? d.source,
  }
}

export function relationUpdate(d: TreeRelation, name: string): RelationUpdate {
  return { id: d.id, name }
}
