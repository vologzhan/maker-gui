import type { EntityUpdate } from '../../api/request/entity'
import type { TreeAttribute, TreeEntity } from '../../api/response/tree'
import type { Uuid } from '../../api/types'

// Строка «☐ many-to-many [select] → [select] →» на странице таблицы (FAQ 2–5, 8–10, 13, 20).
// Неполный выбор (одна колонка в одном select) хранится по id таблицы: переживает обновление
// дерева и переходы между страницами, не перезагрузку (FAQ 20).

/** Текст подсказки у неактивного чекбокса при выключенном PK (FAQ 4). */
export const m2mPkHint = 'Сначала включите PK'

/** Значения двух select: null — колонка не выбрана. */
export type LinkValues = [Uuid | null, Uuid | null]

export interface M2mSelect {
  value: Uuid | null
  /** Варианты: записанные FK-колонки без выбранной в другом select (FAQ 8). */
  options: TreeAttribute[]
  /** Не заполнено (FAQ 10). */
  empty: boolean
  /** FK-таблица выбранной колонки для «Перейти к таблице»; пусто — кнопка неактивна (FAQ 8). */
  fkTable: string
}

export interface M2mRowState {
  checked: boolean
  /** Чекбокс неактивен: связка при выключенном PK (FAQ 4). */
  disabled: boolean
  /** Подсказка у чекбокса; пусто — подсказки нет. */
  hint: string
  selects: [M2mSelect, M2mSelect]
}

/** Тело PUT `/api/entity/:id` (EntityUpdate без пересчёта имени). */
export type M2mBody = Pick<EntityUpdate, 'id' | 'name' | 'm2m' | 'link_columns'>

/** Неполный выбор по id таблицы (FAQ 20). */
const partials = new Map<Uuid, LinkValues>()

/** Связующая пара из дерева: колонки с link в порядке файла, если их ровно две. */
function pairFromTree(entity: TreeEntity): LinkValues | null {
  const ids = entity.attributes.filter((a) => a.link).map((a) => a.id)
  return ids.length === 2 ? [ids[0], ids[1]] : null
}

/** Неполный выбор таблицы: пара из дерева его сбрасывает (FAQ 20). */
function selectionFor(entity: TreeEntity): LinkValues {
  if (pairFromTree(entity)) {
    partials.delete(entity.id)
  }
  return partials.get(entity.id) ?? [null, null]
}

/** Записанные FK-колонки таблицы (черновики не входят). */
function fkColumns(entity: TreeEntity): TreeAttribute[] {
  return entity.attributes.filter((a) => a.fk_table !== '' && !a.draft)
}

/** Значения select: из пары дерева, иначе неполный выбор. */
function currentValues(entity: TreeEntity): LinkValues {
  return pairFromTree(entity) ?? selectionFor(entity)
}

/** Состояние строки m2m таблицы entity по дереву и неполному выбору. */
export function m2mRowState(entity: TreeEntity): M2mRowState {
  const values = currentValues(entity)
  const fks = fkColumns(entity)
  const pkRow = entity.attributes.find((a) => a.pk_row)
  const disabled = entity.m2m && pkRow?.primary_key === false
  const selects = values.map((value, i) => {
    const other = values[1 - i]
    const picked = fks.find((a) => a.id === value)
    return {
      value,
      options: fks.filter((a) => a.id !== other),
      empty: value === null,
      fkTable: picked?.fk_table ?? '',
    }
  }) as [M2mSelect, M2mSelect]

  return { checked: entity.m2m, disabled, hint: disabled ? m2mPkHint : '', selects }
}

/**
 * Выбор колонки в select index. Полная пара — тело PUT; неполная — только запоминается,
 * запроса нет. Очистки нет (FAQ 13).
 */
export function pickLinkColumn(entity: TreeEntity, index: 0 | 1, column: Uuid): M2mBody | null {
  const next: LinkValues = [...currentValues(entity)]
  next[index] = column
  if (next[0] !== null && next[1] !== null) {
    partials.delete(entity.id)
    return { id: entity.id, name: entity.name, m2m: true, link_columns: [next[0], next[1]] }
  }
  partials.set(entity.id, next)
  return null
}

/**
 * Галочка m2m: снятие и включение сбрасывают неполный выбор (FAQ 13). Пара в связке не меняется
 * при включении (правило №9 задаёт бэкенд).
 */
export function toggleM2m(entity: TreeEntity, checked: boolean): M2mBody {
  partials.delete(entity.id)
  return { id: entity.id, name: entity.name, m2m: checked, link_columns: [] }
}
