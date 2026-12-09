import type { AttributeCreate } from '../../api/request/attribute'
import type { TreeAttribute } from '../../api/response/tree'

export interface ColumnRow {
  attribute: TreeAttribute
  /** Длина задаётся только у string (FAQ 10). */
  showLength: boolean
}

/** Строки таблицы колонок. */
export function columnRows(attributes: TreeAttribute[]): ColumnRow[] {
  return attributes.map((attribute) => ({ attribute, showLength: attribute.type === 'string' }))
}

/** Тело создания: тип — переданный (по умолчанию первый в списке, TASK 12). */
export function createColumnBody(entityId: string, id: string, type: string): AttributeCreate {
  return {
    entity_id: entityId, id, name_db: '', type, length: 0, default: '', fk_table: '', fk_type: '',
    nullable: false, primary_key: false,
  }
}
