import { attribute } from '../../api/controller/attribute'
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

export function addTimestampColumn(entityId: string, column: TimestampColumn) {
  return saveOrReport(() => attribute.create(timestampColumnBody(entityId, crypto.randomUUID(), column)))
}

export function addField(parentId: string, part: TablePart, method: string, dtoNames: string[]) {
  const types = typeOptions(treeStore.fieldTypes, dtoNames)
  return saveOrReport(() => field.create(createFieldBody(parentId, part, crypto.randomUUID(), types[0] ?? '', method)))
}

export function addDto(controllerId: string) {
  return saveOrReport(() => dto.create({ controller_id: controllerId, id: crypto.randomUUID(), name: '' }))
}
