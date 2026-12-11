export type ItemKind = 'service' | 'controller' | 'entity' | 'm2m' | 'endpoint' | 'dto' | 'field' | 'column'

const NOUN: Record<ItemKind, string> = {
  service: 'сервис',
  controller: 'контроллер',
  entity: 'таблицу',
  m2m: 'таблицу many-to-many',
  endpoint: 'endpoint',
  dto: 'тип',
  field: 'поле',
  column: 'колонку',
}

const NAME: Record<ItemKind, string> = {
  service: 'Сервис',
  controller: 'Контроллер',
  entity: 'Таблица',
  m2m: 'Таблица many-to-many',
  endpoint: 'Endpoint',
  dto: 'Тип DTO',
  field: 'Поле',
  column: 'Колонка',
}

export function addLabel(kind: ItemKind): string {
  return `Добавить ${NOUN[kind]}`
}

export function addProps(kind: ItemKind, name?: string): { text: string; label: string } {
  return name === undefined ? { text: NAME[kind], label: addLabel(kind) } : { text: name, label: `${addLabel(kind)} ${name}` }
}

export function removeLabel(kind: ItemKind): string {
  return `Удалить ${NOUN[kind]}`
}
