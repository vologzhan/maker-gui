export type Entity = 'service' | 'controller' | 'endpoint' | 'entity' | 'm2m' | 'column' | 'relation' | 'dto' | 'field' | 'container'

export type ItemKind = Exclude<Entity, 'relation' | 'container'>

type Forms = { one: string; many: string; none: string }

export const ENTITY: Record<Entity, Forms> = {
  service: { one: 'Service', many: 'Services', none: 'No services yet.' },
  controller: { one: 'Controller', many: 'Controllers', none: 'No controllers yet.' },
  endpoint: { one: 'Endpoint', many: 'Endpoints', none: 'No endpoints yet.' },
  entity: { one: 'Table', many: 'Tables', none: 'No tables yet.' },
  m2m: { one: 'Many-to-many table', many: 'Many-to-many tables', none: 'No many-to-many tables yet.' },
  column: { one: 'Column', many: 'Columns', none: 'No columns yet.' },
  relation: { one: 'Relation', many: 'Relations', none: 'No relations yet.' },
  dto: { one: 'Dto type', many: 'Dto types', none: 'No dto types yet.' },
  field: { one: 'Field', many: 'Fields', none: 'No fields yet.' },
  container: { one: 'Container', many: 'Containers', none: 'No containers.' },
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
  reloadFromDisk: '↻ Reload from disk',
  refresh: '↻ Refresh',
  composeUp: 'docker compose up -d',
  composeDown: 'docker compose down',
  docker: 'Docker',
  noActions: 'No actions',
  expand: 'Expand',
  collapse: 'Collapse',
  empty: 'Nothing yet.',
  notFilled: 'not filled',
  changeMe: 'change me',
  draft: 'draft',
  draftTitle: (missing: string) => `Draft: not filled ${missing}`,
  migration: 'migration',
  migrationTitle: 'Has an uncommitted migration',
  pendingMigration: (name: string) => `Unapplied migration ${name}`,
  migrationFailed: 'Migration error',
  migrationUp: 'UP',
  migrationDown: 'DOWN',
  showSql: 'Show SQL',
  hideSql: 'Hide SQL',
  showError: 'Show error',
  hideError: 'Hide error',
  m2m: 'many-to-many',
  m2mMark: 'm2m',
  m2mTitle: 'Many-to-many relation',
  m2mHint: 'Choose two tables: the link table gets FK columns to them.',
  m2mPkHint: 'Enable PK first',
  firstTable: 'First table',
  secondTable: 'Second table',
  choose: '— choose —',
  linkColumn: (index: number) => `Link column ${index}`,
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
  removeCount: (count: number) => `Items to delete: ${count}.`,
  removeService: 'The service will be deleted.',
  removeController: 'The controller and its endpoints will be deleted.',
  removeEntity: 'The table and its columns will be deleted.',
  removeEndpoint: 'The endpoint will be deleted.',
  removeColumn: 'The column will be deleted.',
  removeField: 'The field will be deleted.',
  removeDto: 'The dto type will be deleted.',
  removeDtoFields: (count: number) => `Its fields will be deleted too: ${count}.`,
  removeItem: 'The item will be deleted.',
}

export function noun(kind: Entity): string {
  const one = ENTITY[kind].one
  return one.charAt(0).toLowerCase() + one.slice(1)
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
