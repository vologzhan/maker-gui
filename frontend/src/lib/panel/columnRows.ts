import type { AttributeCreate } from '../../api/request/attribute'
import type { TreeAttribute } from '../../api/response/tree'
import { typeDefault } from './columnDefault'
import { hasNameEdit, nameInput } from '../names'

export interface ColumnRow {
  attribute: TreeAttribute
  /** Строка PK таблицы (`pk_row`): тип из int/uuid, NULL и Default не задаются, удалить нельзя. */
  isPk: boolean
  /** Строка PK связки (m2m): вместо корзины — кнопка «enable»/«disable» (FAQ 40). */
  isPkToggle: boolean
  /** Длина задаётся только у string (FAQ 10). */
  showLength: boolean
  /** Колонка-ссылка: показывается FK-таблица; тип FK — в подписи типа (FK int / FK uuid). */
  isFk: boolean
  /** Связующая колонка связки (`link`): без удаления, тип недоступен (FAQ 28). */
  isLink: boolean
}

/** Типы строки PK таблицы (FAQ 2, 8). */
export const pkTypes = ['int', 'uuid']

/** Строки таблицы колонок; m2m — таблица связки (строка PK получает переключатель). */
export function columnRows(attributes: TreeAttribute[], m2m = false): ColumnRow[] {
  return attributes.map((attribute) => ({
    attribute,
    isPk: attribute.pk_row,
    isPkToggle: attribute.pk_row && m2m,
    showLength: attribute.type === 'string',
    isFk: attribute.type === 'fk',
    isLink: attribute.link,
  }))
}

/** Удалить можно обычную колонку: строку PK и связующую колонку — нет (FAQ 2, 28). */
export function canRemove(row: ColumnRow): boolean {
  return !row.isPk && !row.isLink
}

/** Тип связующей колонки не меняется (FAQ 28). */
export function typeLocked(row: ColumnRow): boolean {
  return row.isLink
}

/** Выключенная строка PK связки неактивна целиком, кроме переключателя (FAQ 40). */
export function rowInactive(row: ColumnRow): boolean {
  return row.isPkToggle && !row.attribute.primary_key
}

/**
 * Unique у включённого первичного ключа: показывается отмеченным и заблокированным,
 * хотя флаг не стоит, — ключ и так уникален (ограничение UNIQUE ему не нужно).
 */
export function uniqueByKey(row: ColumnRow): boolean {
  return row.isPk && row.attribute.primary_key
}

/** Имя FK-колонки по умолчанию от бэкенда — <таблица>_<PK таблицы> (FAQ 43); null — не оно. */
function fkDefaultName(a: TreeAttribute): string | null {
  const name = `${a.fk_table}_${a.fk_column}`
  return a.default_name && a.type === 'fk' && a.fk_table !== '' && a.fk_column !== '' && a.name_db === name ? name : null
}

/** Значение поля имени: имя по умолчанию FK-колонки видно, прочие имена по умолчанию — пустое поле (FAQ 4). */
export function columnNameInput(a: TreeAttribute): string {
  return fkDefaultName(a) ?? nameInput(a.default_name, a.name_db)
}

/** Правка имени: показанное имя FK-колонки по умолчанию, оставленное как есть, — не правка. */
export function columnNameEdit(a: TreeAttribute, value: string): boolean {
  return value !== fkDefaultName(a) && hasNameEdit(a.default_name, value)
}

/** Подпись типа колонки в списке: fk — «FK», значение остаётся fk. */
export function typeLabel(type: string): string {
  return type === 'fk' ? 'FK' : type
}

/** Подписи типов строки PK: int — serial, uuid — uuid (значения остаются int/uuid). */
const pkTypeLabels: Record<string, string> = { int: 'PK serial', uuid: 'PK uuid' }

/**
 * Подпись типа в списке строки: у строки PK — pkTypeLabels; у FK-колонки с выбранной таблицей
 * fk — «FK int» / «FK uuid» по типу PK цели; у прочих — typeLabel.
 */
export function rowTypeLabel(row: ColumnRow): (type: string) => string {
  if (row.isPk) return (type) => pkTypeLabels[type] ?? type
  const { type, fk_table, fk_type } = row.attribute
  if (type === 'fk' && fk_table !== '' && fk_type !== '') return (t) => (t === 'fk' ? `FK ${fk_type}` : typeLabel(t))
  return typeLabel
}

/** Варианты типа строки: у строки PK — int/uuid, у остальных — типы колонок. */
export function rowTypeOptions(row: ColumnRow, columnTypes: string[]): string[] {
  return row.isPk ? pkTypes : columnTypes
}

/**
 * Варианты FK-таблицы: все таблицы сервиса вместе с текущей, без пустого выбора; у черновика
 * без таблицы (FAQ 13) select пуст за счёт скрытого варианта Field. Значение, которого нет
 * в списке таблиц, добавляется, чтобы select его показал.
 */
export function fkTableOptions(tables: string[], value: string): string[] {
  const options = [...tables]
  if (value !== '' && !options.includes(value)) options.push(value)

  return options
}

/** Колонки времени с кнопками «+ <имя>» под колонками: тип datetime; created_at — now(), updated_at и deleted_at — NULL. */
export const timestampColumns = [
  { name: 'created_at', nullable: false },
  { name: 'updated_at', nullable: true },
  { name: 'deleted_at', nullable: true },
] as const

export type TimestampColumn = (typeof timestampColumns)[number]

/** Колонка с именем name уже есть в таблице (записанная или черновик): кнопка «+ <имя>» недоступна. */
export function hasColumn(attributes: TreeAttribute[], name: string): boolean {
  return attributes.some((a) => a.name_db === name)
}

/** Тело создания колонки времени: datetime, Default — как у кнопки auto (now(), у Nullable — NULL). */
export function timestampColumnBody(entityId: string, id: string, column: TimestampColumn): AttributeCreate {
  return {
    ...createColumnBody(entityId, id, 'datetime'),
    name_db: column.name,
    nullable: column.nullable,
    default: typeDefault('datetime', column.nullable),
  }
}

/** Тело создания: тип — переданный (по умолчанию первый в списке, TASK 12). */
export function createColumnBody(entityId: string, id: string, type: string): AttributeCreate {
  return {
    entity_id: entityId, id, name_db: '', type, length: 0, default: '', fk_table: '',
    nullable: false, primary_key: false, unique: false,
  }
}
