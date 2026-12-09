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

/** Подпись плюса и пункта меню создания. */
export function addLabel(kind: ItemKind): string {
  return `Добавить ${NOUN[kind]}`
}

/** Подпись корзины и пункта меню удаления. */
export function removeLabel(kind: ItemKind): string {
  return `Удалить ${NOUN[kind]}`
}
