export type Entity = 'service' | 'controller' | 'endpoint' | 'entity' | 'm2m' | 'column' | 'relation' | 'dto' | 'field' | 'container'

export type ItemKind = Exclude<Entity, 'relation' | 'container'>

type Forms = { one: string; many: string; acc: string; none: string }

export const ENTITY: Record<Entity, Forms> = {
  service: { one: 'Сервис', many: 'Сервисы', acc: 'сервис', none: 'Сервисов пока нет.' },
  controller: { one: 'Контроллер', many: 'Контроллеры', acc: 'контроллер', none: 'Контроллеров пока нет.' },
  endpoint: { one: 'Endpoint', many: 'Endpoints', acc: 'endpoint', none: 'Endpoint пока нет.' },
  entity: { one: 'Таблица', many: 'Таблицы', acc: 'таблицу', none: 'Таблиц пока нет.' },
  m2m: { one: 'Таблица many-to-many', many: 'Таблицы many-to-many', acc: 'таблицу many-to-many', none: 'Таблиц many-to-many пока нет.' },
  column: { one: 'Колонка', many: 'Колонки', acc: 'колонку', none: 'Колонок пока нет.' },
  relation: { one: 'Связь', many: 'Связи', acc: 'связь', none: 'Связей пока нет.' },
  dto: { one: 'Тип DTO', many: 'Типы DTO', acc: 'тип', none: 'Типов пока нет.' },
  field: { one: 'Поле', many: 'Поля', acc: 'поле', none: 'Полей пока нет.' },
  container: { one: 'Контейнер', many: 'Контейнеры', acc: 'контейнер', none: 'Контейнеров нет' },
}

export const FIELD = {
  name: 'Имя',
  path: 'Путь',
  groupPath: 'Путь группы',
  method: 'Метод',
  template: 'Шаблон',
  type: 'Тип',
  table: 'Таблица',
  fkTable: 'FK-таблица',
  length: 'Длина',
  unique: 'Unique',
  nullable: 'Nullable',
  default: 'Default',
  array: 'Массив',
  optional: 'Необязательное',
  source: 'Источник',
  joinFrom: 'JoinFrom',
  joinTo: 'JoinTo',
  request: 'Request',
  response: 'Response',
} as const

export function addLabel(kind: ItemKind): string {
  return `Добавить ${ENTITY[kind].acc}`
}

export function removeLabel(kind: ItemKind): string {
  return `Удалить ${ENTITY[kind].acc}`
}

export function addProps(kind: ItemKind, name?: string): { text: string; label: string } {
  return name === undefined ? { text: ENTITY[kind].one, label: addLabel(kind) } : { text: name, label: `${addLabel(kind)} ${name}` }
}
