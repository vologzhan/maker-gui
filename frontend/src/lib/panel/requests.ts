import { defaultFits } from './columnDefault'
import type { AttributeUpdate } from '../../api/request/attribute'
import type { ControllerUpdate } from '../../api/request/controller'
import type { EndpointUpdate } from '../../api/request/endpoint'
import type { EntityUpdate } from '../../api/request/entity'
import type { FieldUpdate } from '../../api/request/field'
import type { RelationUpdate } from '../../api/request/relation'
import type { TreeAttribute, TreeController, TreeEndpoint, TreeEntity, TreeField, TreeRelation } from '../../api/response/tree'

/**
 * Сборка запросов обновления из текущих данных узла (а не из снимка формы):
 * после любого перечитывания дерева, в том числе после 409, форма шлёт свежие значения.
 */

/** Методы HTTP endpoint: выбор на странице endpoint и в окне создания; первый — по умолчанию. */
export const HTTP_METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE']

/** Дерево отдаёт метод как в записи шаблона (`Post`), API принимает верхний регистр (`POST`). */
export function httpMethod(method: string): string {
  return method.toUpperCase()
}

/**
 * Имя в запросе: заданное в change, иначе текущее; у узла с именем по умолчанию — пустое,
 * чтобы правка другого поля не снимала отметку (бэкенд оставит своё имя, FAQ 4, 6).
 */
function keptName(d: { default_name: boolean }, current: string, changed: string | undefined): string {
  return changed ?? (d.default_name ? '' : current)
}

export type AttributeChange = Partial<Omit<AttributeUpdate, 'id'>>

/**
 * Длина бывает только у string, FK-таблица — только у fk: при смене типа на другой они
 * сбрасываются (иначе 400). У PK при смене типа default очищается: gen_random_uuid() у PK serial
 * запрещён (400), default ключа uuid бэкенд ставит сам. FK с таблицей, ставшая другим типом, сохраняет имя (user_id):
 * оно уходит явно, иначе бэкенд дал бы имя по умолчанию не-FK колонки.
 */
export function attributeUpdate(d: TreeAttribute, change: AttributeChange): AttributeUpdate {
  const type = change.type ?? d.type
  const pkTypeChanged = d.pk_row && type !== d.type
  const leavesFk = d.type === 'fk' && d.fk_table !== '' && type !== 'fk'
  const nullable = change.nullable ?? d.nullable
  return {
    id: d.id,
    name_db: leavesFk ? (change.name_db ?? d.name_db) : keptName(d, d.name_db, change.name_db),
    type,
    length: type === 'string' ? (change.length ?? d.length) : 0,
    default: pkTypeChanged ? '' : (change.default ?? keptDefault(d, type, nullable, change.fk_table)),
    fk_table: type === 'fk' ? (change.fk_table ?? d.fk_table) : '',
    nullable,
    primary_key: change.primary_key ?? d.primary_key,
    unique: change.unique ?? d.unique,
  }
}

/**
 * Default при смене типа или Nullable: остаётся, если подходит новому типу (0 у int → float, NULL при
 * включённом Nullable), иначе сбрасывается. Без этих смен — как есть: своё выражение не трогается.
 * Тип FK проверяется по типу PK цели, пока цель та же.
 */
function keptDefault(d: TreeAttribute, type: string, nullable: boolean, fkTable?: string): string {
  if (type === d.type && nullable === d.nullable) return d.default
  const sameTarget = d.type === 'fk' && (fkTable ?? d.fk_table) === d.fk_table
  return defaultFits(d.default, type, nullable, sameTarget ? d.fk_type : '') ? d.default : ''
}

/**
 * При переименовании уходит текущий путь: выведенный из старого имени путь бэкенд
 * сам переводит на новое имя, заданный вручную сохраняет (FAQ 15, models/path.go).
 */
/** Правка таблицы — полное состояние формы: галочка m2m как в дереве, пустая пара — пара не меняется. */
export function entityUpdate(d: TreeEntity, change: { name?: string }): EntityUpdate {
  return { id: d.id, name: change.name ?? d.name, m2m: d.m2m, link_columns: [] }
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
    name: keptName(d, d.name, change.name),
    type: change.type ?? d.type,
    array: change.array ?? d.array,
    optional: change.optional ?? d.optional,
    source: change.source ?? d.source,
  }
}

/** Связь: сохраняется только имя; пустое — автоимя на бэкенде (FAQ 45). */
export function relationUpdate(d: TreeRelation, name: string): RelationUpdate {
  return { id: d.id, name }
}
