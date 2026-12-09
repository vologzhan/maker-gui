import type { FieldCreate } from '../../api/request/field'
import type { TreeController, TreeDto, TreeField, TreeService } from '../../api/response/tree'
import { fieldLocks, type FieldLocks, type FieldPart } from '../fieldType'
import { defaultName } from '../names'
import type { TreeNode } from '../tree'

/** Часть, которой принадлежит таблица: request/response endpoint или поля DTO-типа. */
export type TablePart = FieldPart

export interface FieldRow {
  field: TreeField
  locks: FieldLocks
  /** path-поле: удаляется только изменением пути endpoint (FAQ 36). */
  removable: boolean
}

/** Строки таблицы: блокировки по части и источнику (FAQ 10). */
export function fieldRows(fields: TreeField[], part: TablePart): FieldRow[] {
  return fields.map((field) => {
    const locks = fieldLocks(part, field.source)
    return { field, locks, removable: !locks.name }
  })
}

/** Имя нового поля: среди полей этой части (FAQ 5). */
export function newFieldName(fields: TreeField[]): string {
  return defaultName(fields.map((f) => f.name), 'field', '_')
}

/** Тело создания: тип и источник пусты, поле — черновик до выбора (FAQ 11). */
export function createFieldBody(parentId: string, part: TablePart, fields: TreeField[], id: string): FieldCreate {
  return { parent_id: parentId, id, part, name: newFieldName(fields), type: '', array: false, optional: false, source: '' }
}

/** Имена DTO-типов контроллера (из данных контроллера, не из узлов дерева). */
export function dtoNamesOfController(controller: TreeController): string[] {
  return controller.dtos.map((d) => d.name)
}

/** Имена DTO-типов контроллера, которому принадлежит endpoint. */
export function endpointDtoNames(node: TreeNode): string[] {
  const controller = ancestor(node, 'controller')
  return controller ? dtoNamesOfController(controller.data as TreeController) : []
}

/** Имя нового DTO-типа среди типов контроллера (FAQ 6). */
export function newDtoName(dtos: TreeDto[]): string {
  return defaultName(dtos.map((d) => d.name), 'dto', '_')
}

/** Текст подтверждения удаления типа со счётчиком полей (FAQ 7). */
export function dtoRemoveText(fieldCount: number): string {
  return fieldCount > 0 ? `Вместе с ним будет удалено полей: ${fieldCount}.` : 'Тип будет удалён.'
}

/** Поля показываются только у сервисов с полями (FAQ 13): у go таблиц нет. */
export function hasFieldsOf(node: TreeNode): boolean {
  const service = ancestor(node, 'service')
  return service ? (service.data as TreeService).has_fields : false
}

function ancestor(node: TreeNode, kind: TreeNode['kind']): TreeNode | null {
  let n: TreeNode | null = node
  while (n && n.kind !== kind) n = n.parent
  return n
}
