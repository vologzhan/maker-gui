import type { AttributeCreate } from '../../api/request/attribute'
import type { TreeAttribute } from '../../api/response/tree'

export interface ColumnRow {
  attribute: TreeAttribute
  /** Строка PK таблицы (`pk_row`): тип из int/uuid, NULL и Default не задаются, удалить нельзя. */
  isPk: boolean
  /** Строка PK связки (m2m): вместо метки — переключатель «Включить» (FAQ 40). */
  isPkToggle: boolean
  /** Длина задаётся только у string (FAQ 10). */
  showLength: boolean
  /** Колонка-ссылка: показываются FK-таблица, FK-колонка и FK-тип (TASK). */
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

/** Варианты типа строки: у строки PK — int/uuid, у остальных — типы колонок. */
export function rowTypeOptions(row: ColumnRow, columnTypes: string[]): string[] {
  return row.isPk ? pkTypes : columnTypes
}

/**
 * Варианты FK-таблицы: пустой выбор (черновик, FAQ 13), все таблицы сервиса вместе с текущей;
 * значение, которого нет в списке таблиц, добавляется, чтобы select его показал.
 */
export function fkTableOptions(tables: string[], value: string): string[] {
  const options = ['', ...tables]
  if (value !== '' && !options.includes(value)) options.push(value)

  return options
}

/** Тело создания: тип — переданный (по умолчанию первый в списке, TASK 12). */
export function createColumnBody(entityId: string, id: string, type: string): AttributeCreate {
  return {
    entity_id: entityId, id, name_db: '', type, length: 0, default: '', fk_table: '',
    nullable: false, primary_key: false, unique: false,
  }
}
