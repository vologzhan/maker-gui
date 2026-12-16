
export const NULL_DEFAULT = 'NULL'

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

export function typeDefault(type: string, nullable: boolean): string {
  return nullable ? NULL_DEFAULT : (TYPE_DEFAULTS[type] ?? '')
}

const REF_TYPES = ['fk', 'ek']

const quoted = /^'(?:[^']|'')*'$/
const now = /^(now\(\)|current_timestamp|current_date|current_time|localtimestamp|localtime)$/i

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

export function defaultFits(value: string, type: string, nullable: boolean, refType = ''): boolean {
  const v = value.trim()
  if (v === '') return true
  if (v.toUpperCase() === NULL_DEFAULT) return nullable
  const fits = FITS[REF_TYPES.includes(type) ? refType : type]

  return fits ? fits(v) : false
}
