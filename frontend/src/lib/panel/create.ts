import { attribute } from '../../api/controller/attribute'
import { controller } from '../../api/controller/controller'
import { endpoint } from '../../api/controller/endpoint'
import { entity } from '../../api/controller/entity'
import { service } from '../../api/controller/service'
import { dto } from '../../api/controller/dto'
import { dtoFile } from '../../api/controller/dto-file'
import { field } from '../../api/controller/field'
import { saveOrReport } from '../actions'
import { focusRow } from '../focusRow'
import type { SourceFlags } from '../fieldType'
import { NO_SOURCES } from '../fieldType'
import { treeStore } from '../state.svelte'
import { createColumnBody, timestampColumnBody, type TimestampColumn } from './columnRows'
import { createFieldBody } from './fieldRows'
import type { DtoSection } from '../tree'
import { HTTP_METHODS } from './requests'

async function addRow(send: (id: string) => Promise<unknown>, rowKey = (id: string) => id): Promise<void> {
  const id = crypto.randomUUID()
  await saveOrReport(() => send(id))
  await focusRow(rowKey(id))
}

export function addColumn(entityId: string) {
  return addRow((id) => attribute.create(createColumnBody(entityId, id, treeStore.columnTypes[0] ?? '')))
}

export async function addLinkColumn(entityId: string, table: string): Promise<string | null> {
  const id = crypto.randomUUID()
  let created = false
  await saveOrReport(async () => {
    const { name } = await attribute.name({ entity_id: entityId, id, fk_table: table, ek_service: '', ek_table: '' })
    const result = await attribute.create({ ...createColumnBody(entityId, id, 'fk'), name_db: name, fk_table: table })
    created = true
    return result
  })
  return created ? id : null
}

export function addTimestampColumn(entityId: string, column: TimestampColumn) {
  return addRow((id) => attribute.create(timestampColumnBody(entityId, id, column)))
}

export function addField(dtoId: string, sources: SourceFlags = NO_SOURCES) {
  return addRow((id) => field.create(createFieldBody(dtoId, id, treeStore.fieldTypes[0] ?? '', '', sources)))
}

export function addDto(fileId: string) {
  return addRow((id) => dto.create({ file_id: fileId, id, name: '', draft: true }))
}

export function addDraftFile(serviceId: string, section: DtoSection) {
  return addRow((id) => dtoFile.create({ service_id: serviceId, id, section, name: '', draft: true }), (id) => `dtoFile:${id}`)
}

export function addDraftService() {
  return addRow((id) => service.create({ id, name: '', template: treeStore.templates[0] ?? '', draft: true }), (id) => `service:${id}`)
}

export function addDraftController(serviceId: string) {
  return addRow((id) => controller.create({ service_id: serviceId, id, name: '', path: '', draft: true }), (id) => `controller:${id}`)
}

export function addDraftEntity(serviceId: string) {
  return addRow((id) => entity.create({ service_id: serviceId, id, name: '', link_tables: [], draft: true }), (id) => `entity:${id}`)
}

export function addDraftEndpoint(controllerId: string) {
  return addRow((id) => endpoint.create({ controller_id: controllerId, id, name: '', method: HTTP_METHODS[0], path: '', draft: true }), (id) => `endpoint:${id}`)
}
