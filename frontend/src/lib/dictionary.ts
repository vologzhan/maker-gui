export type Entity = 'service' | 'api' | 'controller' | 'endpoint' | 'request' | 'response' | 'file' | 'dto' | 'entity' | 'column' | 'relation' | 'field' | 'container' | 'client' | 'env'

export type ItemKind = Exclude<Entity, 'relation' | 'container'>

type Forms = { one: string; many: string }

export const ENTITY: Record<Entity, Forms> = {
  service: { one: 'Service', many: 'Services' },
  api: { one: 'API', many: 'API' },
  controller: { one: 'Controller', many: 'Controllers' },
  endpoint: { one: 'Endpoint', many: 'Endpoints' },
  request: { one: 'Request', many: 'Requests' },
  response: { one: 'Response', many: 'Responses' },
  file: { one: 'File', many: 'Files' },
  dto: { one: 'Dto', many: 'Dtos' },
  entity: { one: 'Table', many: 'Tables' },
  column: { one: 'Column', many: 'Columns' },
  relation: { one: 'Relation', many: 'Relations' },
  field: { one: 'Field', many: 'Fields' },
  container: { one: 'Container', many: 'Containers' },
  client: { one: 'Client', many: 'Clients' },
  env: { one: 'Env', many: 'Envs' },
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
  ekTable: 'EK table',
  refTable: 'FK / EK table',
  length: 'Length',
  unique: 'Unique',
  nullable: 'Nullable',
  default: 'Default',
  array: 'Array',
  optional: 'Optional',
  source: 'Source',
  header: 'Header',
  file: 'File',
  dto: 'Dto',
  joinFrom: 'JoinFrom',
  joinTo: 'JoinTo',
  request: 'Request',
  response: 'Response',
  url: 'URL',
  timeout: 'Timeout, ms',
  retries: 'Retries',
} as const

export const SOURCE = { path: 'path', header: 'header', body: 'body', query: 'query' } as const

export const STALE_KIND: Record<string, string> = { endpoint: 'Endpoint', dto: 'Dto', field: 'Field' }
export const STALE_CHANGE: Record<string, string> = { removed: 'removed', changed: 'changed' }

export const TEXT = {
  create: 'Create',
  cancel: 'Cancel',
  close: 'Close',
  delete: 'Delete',
  rename: 'Rename',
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
  clientManual: 'Manual client',
  clientUrlHint: 'Leave empty to take the address from the source service.',
  clientSourceOf: (name: string) => `Source: ${name}`,
  clientSourceMissing: 'The source service was not found.',
  clientStale: 'The source changed outside maker-gui. The client code is rewritten only by Update.',
  clientStaleMark: 'outdated',
  staleLine: (kind: string, change: string, text: string) => `${STALE_KIND[kind] ?? kind} ${text}: ${STALE_CHANGE[change] ?? change}`,
  clientUpdate: '↻ Update client',
  clientEndpoints: 'Endpoints',
  clientFields: 'Fields',
  clientNoSharedRetries: 'Shared retries do not apply to POST and PATCH.',
  clientNoItems: 'The source service has no written endpoints.',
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
  notWholeNumber: 'Enter a whole number.',
  noName: '(no name)',
  changeMe: 'change me',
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
  firstTable: 'First table',
  secondTable: 'Second table',
  linkColumns: 'Table columns',
  linkTables: 'All tables',
  linkColumn: (index: number) => `Link column ${index}`,
  goToService: 'Go to service',
  goToTable: 'Go to table',
  goToController: 'Go to controller',
  goToEndpoint: 'Go to endpoint',
  goToDto: 'Go to Dto',
  goToClient: 'Go to client',
  goToFile: 'Go to file',
  usedBy: 'Used by',
  notUsed: 'Not used',
  moveDtoTitle: (name: string, file: string) => `Move Dto${quoted(name)} to file "${file}"?`,
  move: 'Move',
  createDto: 'Create Dto…',
  noneDto: 'None',
  emptiedNotes: 'Request or Response will become empty',
  manualNotes: 'Hand-written code to check',
  externalNotes: 'Other services will change',
  reviewChanges: 'Review changes',
  changeItemTitle: (noun: string, name: string) => `Change ${noun}${quoted(name)}?`,
  newFile: 'New file',
  dtoNotChosen: 'Dto not selected',
  dtoNotFound: 'Dto not found',
  changeDtoTitle: 'Change Dto of endpoint?',
  tableNotChosen: 'Table not selected',
  tableNotFound: 'Table not found',
  typeUnknownInFile: (error: string) => `Type in file not recognized: ${error}`,
  typeUnknownInCode: (error: string) => `Type in code not recognized: ${error}`,
  auto: 'auto',
  defaultAuto: 'Default auto',
  noDefault: 'The type has no default value',
  defaultValue: (value: string) => `Default value: ${value}`,
  confirmName: (name: string) => `Type "${name}" to confirm`,
  removeTitle: (noun: string, name: string) => `Delete ${noun}${quoted(name)}?`,
  removeItemTitle: (name: string) => `Delete "${name}"?`,
  keep: 'Keep',
  all: 'All',
  allOf: (action: string) => `${action} all`,
  draftMark: 'draft',
  deleteColumn: 'Delete column',
  deleteField: 'Delete field',
  deleteTable: 'Delete table',
  linksChanged: 'Links have changed. Check the list again.',
  renameTitle: (noun: string, from: string, to: string) => `Rename ${noun}${quoted(from)} to "${to}"?`,
  changePkTitle: (table: string) => `Change primary key${quoted(table, ' of')}?`,
  pkRecreated: 'Current values of the key and its linked columns will be lost.',
  captioned: (caption: string, value: string) => `${caption}: ${value}`,
  renamed: (from: string, to: string) => `${from} → ${to}`,
  linkedTo: (name: string, parent: string) => `${name}, linked to ${parent}`,
  changeColumnTitle: (column: string) => `Change column${quoted(column)}?`,
  m2mChangeTitle: (table: string) => `Change many-to-many${quoted(table, ' of')}?`,
  removeAlone: (noun: string) => `The ${noun} will be deleted.`,
  removeWith: 'This will also delete:',
  show: 'Show',
  hide: 'Hide',
  namesOf: (action: string, kind: Entity) => `${action} ${lower(ENTITY[kind].many)}`,
  migrationMayFail: 'The migration may fail: some linked columns are NOT NULL and their tables may have rows.',
  removeItem: 'The item will be deleted.',
}

function quoted(name: string, before = ''): string {
  return name === '' ? '' : `${before} "${name}"`
}

const lower = (text: string) => (/^(Dto|API)/.test(text) ? text : text.charAt(0).toLowerCase() + text.slice(1))

export function noun(kind: Entity): string {
  return lower(ENTITY[kind].one)
}

export function noneLabel(kind: Entity): string {
  return `No ${lower(ENTITY[kind].many)}`
}

export function actionTitle(action: string, kind = ''): string {
  if (action === 'unlink' || action === 'keep') return TEXT.keep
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
