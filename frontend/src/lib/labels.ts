/** Виды элементов, для которых есть кнопки «+» и корзина и пункты меню создания (FAQ 13). */
export type ItemKind = 'service' | 'controller' | 'entity' | 'endpoint' | 'dto' | 'field' | 'column'

/** Существительное в винительном падеже: «Добавить <что>», «Удалить <что>». Единственное место этих слов. */
const NOUN: Record<ItemKind, string> = {
  service: 'сервис',
  controller: 'контроллер',
  entity: 'таблицу',
  endpoint: 'endpoint',
  dto: 'тип',
  field: 'поле',
  column: 'колонку',
}

/** Имя вида в именительном падеже: видимый текст плюса под списком «+ <что>». */
const NAME: Record<ItemKind, string> = {
  service: 'Сервис',
  controller: 'Контроллер',
  entity: 'Таблица',
  endpoint: 'Endpoint',
  dto: 'Тип DTO',
  field: 'Поле',
  column: 'Колонка',
}

/** Текст плюса под списком: «+ Таблица» (плюс — иконка). */
export function addText(kind: ItemKind): string {
  return NAME[kind]
}

/** Текст плюса связки m2m под списком таблиц. */
export const M2M_ADD_TEXT = 'Таблица many-to-many'

/** Подпись пункта меню создания связки m2m. */
export const M2M_ADD_LABEL = 'Добавить таблицу many-to-many'

/** Подпись плюса и пункта меню создания. */
export function addLabel(kind: ItemKind): string {
  return `Добавить ${NOUN[kind]}`
}

/** Подпись корзины и пункта меню удаления. */
export function removeLabel(kind: ItemKind): string {
  return `Удалить ${NOUN[kind]}`
}
