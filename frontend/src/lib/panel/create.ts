import { attribute } from '../../api/controller/attribute'
import { controller } from '../../api/controller/controller'
import { endpoint } from '../../api/controller/endpoint'
import { entity } from '../../api/controller/entity'
import { service } from '../../api/controller/service'
import { dto } from '../../api/controller/dto'
import { field } from '../../api/controller/field'
import { saveOrReport } from '../actions'
import { typeOptions } from '../fieldType'
import { treeStore } from '../state.svelte'
import { createColumnBody, timestampColumnBody, type TimestampColumn } from './columnRows'
import { createFieldBody, type TablePart } from './fieldRows'

export function addColumn(entityId: string) {
  return saveOrReport(() => attribute.create(createColumnBody(entityId, crypto.randomUUID(), treeStore.columnTypes[0] ?? '')))
}

export async function addLinkColumn(entityId: string, table: string): Promise<string | null> {
  const id = crypto.randomUUID()
  let created = false
  await saveOrReport(async () => {
    const { name } = await attribute.name({ entity_id: entityId, id, fk_table: table })
    const result = await attribute.create({ ...createColumnBody(entityId, id, 'fk'), name_db: name, fk_table: table })
    created = true
    return result
  })
  return created ? id : null
}

export function addTimestampColumn(entityId: string, column: TimestampColumn) {
  return saveOrReport(() => attribute.create(timestampColumnBody(entityId, crypto.randomUUID(), column)))
}

export function addField(parentId: string, part: TablePart, method: string, dtoNames: string[]) {
  const types = typeOptions(treeStore.fieldTypes, dtoNames)
  return saveOrReport(() => field.create(createFieldBody(parentId, part, crypto.randomUUID(), types[0] ?? '', method)))
}

export function addDto(controllerId: string) {
  return saveOrReport(() => dto.create({ controller_id: controllerId, id: crypto.randomUUID(), name: '', draft: true }))
}

export function addDraftService() {
  return saveOrReport(() => service.create({ id: crypto.randomUUID(), name: '', template: treeStore.templates[0] ?? '', draft: true }))
}

export function addDraftController(serviceId: string) {
  return saveOrReport(() => controller.create({ service_id: serviceId, id: crypto.randomUUID(), name: '', path: '', draft: true }))
}

export function addDraftEntity(serviceId: string) {
  return saveOrReport(() => entity.create({ service_id: serviceId, id: crypto.randomUUID(), name: '', link_tables: [], draft: true }))
}

export function addDraftEndpoint(controllerId: string) {
  return saveOrReport(() => endpoint.create({ controller_id: controllerId, id: crypto.randomUUID(), name: '', method: '', path: '', draft: true }))
}
