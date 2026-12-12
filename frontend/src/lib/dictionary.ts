export type Entity = 'service' | 'controller' | 'endpoint' | 'entity' | 'column' | 'relation' | 'dto' | 'field' | 'container'

export type ItemKind = Exclude<Entity, 'relation' | 'container'>

type Forms = { one: string; many: string }

export const ENTITY: Record<Entity, Forms> = {
  service: { one: 'Service', many: 'Services' },
  controller: { one: 'Controller', many: 'Controllers' },
  endpoint: { one: 'Endpoint', many: 'Endpoints' },
  entity: { one: 'Table', many: 'Tables' },
  column: { one: 'Column', many: 'Columns' },
  relation: { one: 'Relation', many: 'Relations' },
  dto: { one: 'Dto type', many: 'Dto types' },
  field: { one: 'Field', many: 'Fields' },
  container: { one: 'Container', many: 'Containers' },
}

export const FIELD = {
  name: 'Name',
  path: 'Path',
  groupPath: 'Group path',
  method: 'Method',
  template: 'Template',
  type: 'Type',
  table: 'Table',
  fkTable: 'FK table',
  length: 'Length',
  unique: 'Unique',
  nullable: 'Nullable',
  default: 'Default',
  array: 'Array',
  optional: 'Optional',
  source: 'Source',
  joinFrom: 'JoinFrom',
  joinTo: 'JoinTo',
  request: 'Request',
  response: 'Response',
} as const

export const TEXT = {
  create: 'Create',
  cancel: 'Cancel',
  close: 'Close',
  delete: 'Delete',
  rename: 'Rename',
  apply: 'Apply',
  applyMigrations: 'Apply migrations',
  migrationsApplied: (service: string) => `Migrations of service ${service} applied`,
  change: 'Change',
  changeTemplateTitle: 'Change template?',
  changeTemplateText: 'Files of the current template will be replaced, your edits in them will be lost.',
  reloadFromDisk: '↻ Reload from disk',
  refresh: '↻ Refresh',
  composeUp: 'docker compose up -d',
  composeDown: 'docker compose down',
  docker: 'Docker',
  dockerRunning: 'Docker is running',
  dockerStopped: 'Docker is not running',
  dockerStarting: 'Docker is starting',
  dockerError: 'Docker error',
  dockerState: { ok: 'running', starting: 'starting…', error: 'error', off: 'stopped' },
  noActions: 'No actions',
  expand: 'Expand',
  collapse: 'Collapse',
  empty: 'Nothing yet.',
  notFilled: 'not filled',
  migration: 'Migration',
  newMigration: 'New migration',
  newMigrationTitle: 'Has an unapplied migration',
  noMigration: 'No new migration',
  migrationFailed: 'Migration error',
  migrationUp: 'UP',
  migrationDown: 'DOWN',
  m2m: 'many-to-many',
  m2mMark: 'm2m',
  m2mHint: 'Choose two tables: the link table gets FK columns to them.',
  m2mPkHint: 'Enable PK first',
  firstTable: 'First table',
  secondTable: 'Second table',
  choose: '— choose —',
  linkColumn: (index: number) => `Link column ${index}`,
  goToService: 'Go to service',
  goToTable: 'Go to table',
  goToController: 'Go to controller',
  goToEndpoint: 'Go to endpoint',
  tableNotChosen: 'Table not selected',
  tableNotFound: 'Table not found',
  typeUnknownInFile: (error: string) => `Type in file not recognized: ${error}`,
  typeUnknownInCode: (error: string) => `Type in code not recognized: ${error}`,
  auto: 'auto',
  defaultAuto: 'Default auto',
  noDefault: 'The type has no default value',
  defaultValue: (value: string) => `Default value: ${value}`,
  enable: 'enable',
  disable: 'disable',
  enablePk: 'Enable PK',
  disablePk: 'Disable PK',
  disablePkTitle: 'Disable PK: the key becomes the two link columns',
  confirmName: (name: string) => `Type "${name}" to confirm`,
  removeTitle: (noun: string, name: string) => `Delete ${noun} "${name}"?`,
  removeItemTitle: (name: string) => `Delete "${name}"?`,
  unlink: 'Unlink',
  keep: 'Keep',
  all: 'All',
  allOf: (action: string) => `${action} all`,
  draftMark: 'draft',
  deleteColumn: 'Delete column',
  deleteField: 'Delete field',
  deleteTable: 'Delete table',
  deleteWholeTable: 'Delete removes the whole table',
  unlinkColumnHint: 'Unlink keeps the column and its data. Choose a new table for it later.',
  unlinkFieldHint: 'Unlink keeps the field. Choose a new type for it later.',
  linksChanged: 'Links have changed. Check the list again.',
  renameTitle: (noun: string, from: string, to: string) => `Rename ${noun} "${from}" to "${to}"?`,
  namesFollow: 'Auto-generated names that can follow:',
  changePkTitle: (table: string) => `Change primary key of "${table}"?`,
  disablePkConfirm: (table: string) => `Disable primary key of "${table}"?`,
  pkRecreated: (count: number) => `The key and ${count} linked ${counted('column', count)} will be recreated. Their current values will be lost.`,
  compositeKey: (first: string, second: string) => `The key becomes ${first} + ${second}.`,
  renamed: (from: string, to: string) => `${from} → ${to}`,
  linkedTo: (name: string, parent: string) => `${name}, linked to ${parent}`,
  changeColumnTitle: (column: string) => `Change column "${column}"?`,
  m2mChangeTitle: (table: string) => `Change many-to-many of "${table}"?`,
  removeAlone: (noun: string) => `The ${noun} will be deleted.`,
  removeWith: (parts: string) => `This will also delete: ${parts}.`,
  removeEntityWith: (count: string) => `The table and its ${count} will be deleted.`,
  removeDtoWith: (count: string) => `The dto type and its ${count} will be deleted.`,
  showNames: 'Show names',
  hideNames: 'Hide names',
  migrationMayFail: 'The migration may fail: some linked columns are NOT NULL and their tables may have rows.',
  removeItem: 'The item will be deleted.',
}

const lower = (text: string) => text.charAt(0).toLowerCase() + text.slice(1)

export function noun(kind: Entity): string {
  return lower(ENTITY[kind].one)
}

export function noneLabel(kind: Entity): string {
  return `No ${lower(ENTITY[kind].many)}`
}

export function actionTitle(action: string, kind = ''): string {
  if (action === 'unlink') return TEXT.unlink
  if (action === 'keep') return TEXT.keep
  if (action === 'rename') return TEXT.rename
  if (kind === 'table') return TEXT.deleteTable
  if (kind === 'field') return TEXT.deleteField
  if (kind === 'column') return TEXT.deleteColumn
  return TEXT.delete
}

function counted(kind: Entity, count: number): string {
  return lower(count === 1 ? ENTITY[kind].one : ENTITY[kind].many)
}

export function plural(kind: Entity, count: number): string {
  return `${count} ${counted(kind, count)}`
}

export function addLabel(kind: ItemKind): string {
  return `Add ${noun(kind)}`
}

export function removeLabel(kind: ItemKind): string {
  return `Delete ${noun(kind)}`
}

export function addProps(kind: ItemKind, name?: string): { text: string; label: string } {
  return name === undefined ? { text: ENTITY[kind].one, label: addLabel(kind) } : { text: name, label: `${addLabel(kind)} ${name}` }
}
