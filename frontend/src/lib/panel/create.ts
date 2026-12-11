import { attribute } from '../../api/controller/attribute'
import { dto } from '../../api/controller/dto'
import { field } from '../../api/controller/field'
import { reportSaveError, saveForm } from '../actions'
import { typeOptions } from '../fieldType'
import { treeStore } from '../state.svelte'
import { createColumnBody, timestampColumnBody, type TimestampColumn } from './columnRows'
import { createFieldBody, type TablePart } from './fieldRows'

async function run(op: () => Promise<unknown>) {
  try {
    await saveForm(op)
  } catch (error) {
    reportSaveError(error)
  }
}

export function addColumn(entityId: string) {
  return run(() => attribute.create(createColumnBody(entityId, crypto.randomUUID(), treeStore.columnTypes[0] ?? '')))
}

export function addTimestampColumn(entityId: string, column: TimestampColumn) {
  return run(() => attribute.create(timestampColumnBody(entityId, crypto.randomUUID(), column)))
}

export function addField(parentId: string, part: TablePart, method: string, dtoNames: string[]) {
  const types = typeOptions(treeStore.fieldTypes, dtoNames)
  return run(() => field.create(createFieldBody(parentId, part, crypto.randomUUID(), types[0] ?? '', method)))
}

export function addDto(controllerId: string) {
  return run(() => dto.create({ controller_id: controllerId, id: crypto.randomUUID(), name: '' }))
}
