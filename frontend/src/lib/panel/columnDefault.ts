/**
 * Default колонки (SQL-выражение, уходит в DEFAULT как есть): значение по типу для кнопки «auto»
 * и проверка, подходит ли уже заданное значение типу, — при смене типа и Nullable оно сохраняется,
 * только если подходит.
 */

/** NULL — значение по умолчанию у колонки с Nullable. */
export const NULL_DEFAULT = 'NULL'

/** Значение по типу; '' — у типа его нет (FK без Nullable: ссылка на несуществующую строку). */
const TYPE_DEFAULTS: Record<string, string> = {
  int: '0',
  float: '0',
  bool: 'false',
  string: "''",
  text: "''",
  uuid: 'gen_random_uuid()',
  json: "'{}'",
  datetime: 'now()',
  date: 'now()',
  time: 'now()',
}

/** Значение по умолчанию для типа: у Nullable — NULL. */
export function typeDefault(type: string, nullable: boolean): string {
  return nullable ? NULL_DEFAULT : (TYPE_DEFAULTS[type] ?? '')
}

const quoted = /^'(?:[^']|'')*'$/
const now = /^(now\(\)|current_timestamp|current_date|current_time|localtimestamp|localtime)$/i

/** Проверки значения по типу. Тип FK проверяется по типу PK цели (fkType). */
const FITS: Record<string, (v: string) => boolean> = {
  int: (v) => /^-?\d+$/.test(v),
  float: (v) => /^-?\d+(\.\d+)?$/.test(v),
  bool: (v) => /^(true|false)$/i.test(v),
  string: (v) => quoted.test(v),
  text: (v) => quoted.test(v),
  uuid: (v) => /^gen_random_uuid\(\)$/i.test(v) || /^'[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}'$/i.test(v),
  json: (v) => quoted.test(v) && isJson(v.slice(1, -1).replaceAll("''", "'")),
  datetime: (v) => now.test(v),
  date: (v) => now.test(v),
  time: (v) => now.test(v),
}

function isJson(s: string): boolean {
  try {
    JSON.parse(s)
    return true
  } catch {
    return false
  }
}

/**
 * Подходит ли значение value колонке типа type: пустое — всегда; NULL — только у Nullable;
 * прочее — по виду значения (0 подходит int и float, '' — string и text, now() — datetime, date, time).
 */
export function defaultFits(value: string, type: string, nullable: boolean, fkType = ''): boolean {
  const v = value.trim()
  if (v === '') return true
  if (v.toUpperCase() === NULL_DEFAULT) return nullable
  const fits = FITS[type === 'fk' ? fkType : type]

  return fits ? fits(v) : false
}
