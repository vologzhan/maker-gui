/** Узел шаблона в том виде, в каком его распарсил движок maker. */
export type TemplateNode =
  | { type: 'text'; value?: string }
  | { type: 'line_feed'; count: number }
  | {
      type: 'insert'
      namespace?: string
      name?: string
      key?: boolean
      /** регистр вывода значения (Insert.Func); пусто — форма `Namespace➡Name` */
      case?: string
      /** литерал условия `↔…` */
      items?: TemplateNode[]
    }
  | { type: 'template'; entry?: boolean; items?: TemplateNode[] }
  | { type: 'imports'; imports?: TemplateImport[] }
  | { type: 'key' }

export interface TemplateImport {
  name: TemplateNode[]
  alias?: TemplateNode[]
  entry?: boolean
}

export interface TemplateFs {
  name: TemplateNode[]
  /** имя начиналось с `{!}` (движок хранит это не в имени, а цепочкой NextInKeyPath) */
  key_path?: boolean
  is_dir: boolean
  children?: TemplateFs[]
  content?: TemplateNode[]
}

export interface TemplateTree {
  items: TemplateFs[]
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message)
  }
}

async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })

  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`
    try {
      const data = await res.json()
      if (data?.message) message = data.message
    } catch {
      // тело не JSON — оставляем статус
    }
    throw new ApiError(message, res.status)
  }

  return res.json() as Promise<T>
}

interface List<T> {
  items: T[]
}

const items = <T>(p: Promise<List<T>>) => p.then((r) => r.items ?? [])

export const newId = () => crypto.randomUUID()

// шаблоны

export function getTemplateTree(set: string): Promise<TemplateTree> {
  return request<TemplateTree>('GET', `api/template?set=${encodeURIComponent(set)}`)
}

// сервисы

export interface Service {
  id: string
  name: string
  /** набор шаблонов, по которому прочитан сервис: go — сервисы, maker — сам maker-gui */
  template: string
  entities: boolean
  controllers: boolean
  /** пути endpoint задаются отдельно от имён */
  route_paths: boolean
  /** имена endpoint уникальны во всём сервисе: типы request/response без префикса контроллера */
  shared_types: boolean
  read_only: boolean
}

/** Ключ сервиса, который не меняется, когда исходники перечитываются (id меняется). */
export const serviceKey = (s: Pick<Service, 'template' | 'name'>) => `${s.template}/${s.name}`

/** Имя сервиса для показа: сервисы набора go живут в папках <name>-service. */
export const serviceLabel = (s: Pick<Service, 'template' | 'name'>) =>
  s.template === 'go' ? `${s.name}-service` : s.name

/** Корень шаблонов сервиса в дереве шаблонов набора. */
export const serviceTemplateRoot = (s: Pick<Service, 'template'>) =>
  s.template === 'go' ? '{!service-name}-service' : '{!service-name}'

/** Папка контроллеров относительно корня сервиса. */
export const controllerDir = (s: Pick<Service, 'template'>) =>
  s.template === 'go' ? 'http/controller' : 'backend/controller'

export const listServices = () => items(request<List<Service>>('GET', 'api/service'))
export const createService = (name: string) => request('POST', 'api/service', { id: newId(), name })
/** Перечитать исходники с диска (после правок в редакторе). */
export const reloadSources = () => request('POST', 'api/service/reload')

// модели БД

export interface Attribute {
  id: string
  name_db: string
  type_db: string
  default: string
  fk_table: string
  fk_type: string
  nullable: boolean
  primary_key: boolean
}

export type AttributeData = Omit<Attribute, 'id'>

export interface Entity {
  id: string
  name_db: string
  name_plural: string
  attributes: Attribute[]
}

export const listEntities = (serviceId: string) => items(request<List<Entity>>('GET', `api/entity/service/${serviceId}`))

export async function createEntity(serviceId: string, nameDb: string, namePlural: string): Promise<string> {
  const id = newId()
  await request('POST', `api/entity/service/${serviceId}`, { id, name_db: nameDb, name_plural: namePlural })
  return id
}

export const updateEntity = (id: string, nameDb: string, namePlural: string) =>
  request('PUT', `api/entity/${id}`, { name_db: nameDb, name_plural: namePlural })

export const deleteEntity = (id: string) => request('DELETE', `api/entity/${id}`)

export const createAttribute = (entityId: string, data: AttributeData) =>
  request('POST', `api/attribute/entity/${entityId}`, { id: newId(), ...data })

export const updateAttribute = (id: string, data: AttributeData) => request('PUT', `api/attribute/${id}`, data)

export const deleteAttribute = (id: string) => request('DELETE', `api/attribute/${id}`)

// контроллеры

export const HTTP_METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'] as const

export interface Endpoint {
  id: string
  name: string
  method: string
  /** путь относительно контроллера */
  path: string
  /** адрес, по которому endpoint доступен */
  full_path: string
}

export interface Controller {
  id: string
  name: string
  /** префикс адресов контроллера */
  path: string
  endpoints: Endpoint[]
}

export const listControllers = (serviceId: string) =>
  items(request<List<Controller>>('GET', `api/controller/service/${serviceId}`))

export const createController = (serviceId: string, name: string) =>
  request('POST', `api/controller/service/${serviceId}`, { id: newId(), name })

export const updateController = (id: string, name: string) => request('PUT', `api/controller/${id}`, { name })

export const deleteController = (id: string) => request('DELETE', `api/controller/${id}`)

export const createEndpoint = (controllerId: string, name: string, method: string, path: string) =>
  request('POST', `api/endpoint/controller/${controllerId}`, { id: newId(), name, method, path })

export const updateEndpoint = (id: string, name: string, method: string, path: string) =>
  request('PUT', `api/endpoint/${id}`, { name, method, path })

export const deleteEndpoint = (id: string) => request('DELETE', `api/endpoint/${id}`)
