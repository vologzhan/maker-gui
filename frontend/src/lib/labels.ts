export type ItemKind = 'service' | 'controller' | 'entity' | 'endpoint' | 'dto' | 'field' | 'column'

const NOUN: Record<ItemKind, string> = {
  service: 'сервис',
  controller: 'контроллер',
  entity: 'таблицу',
  endpoint: 'endpoint',
  dto: 'тип',
  field: 'поле',
  column: 'колонку',
}

const NAME: Record<ItemKind, string> = {
  service: 'Сервис',
  controller: 'Контроллер',
  entity: 'Таблица',
  endpoint: 'Endpoint',
  dto: 'Тип DTO',
  field: 'Поле',
  column: 'Колонка',
}

export function addText(kind: ItemKind): string {
  return NAME[kind]
}

export const M2M_ADD_TEXT = 'Таблица many-to-many'

export const M2M_ADD_LABEL = 'Добавить таблицу many-to-many'

export function addLabel(kind: ItemKind): string {
  return `Добавить ${NOUN[kind]}`
}

export function removeLabel(kind: ItemKind): string {
  return `Удалить ${NOUN[kind]}`
}
