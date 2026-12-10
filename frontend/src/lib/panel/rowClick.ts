/** Обстоятельства клика по строке списка (ListRow). */
export interface RowClick {
  /** Клик внутри ячейки кнопок: плюс, корзина и диалог удаления, который рендерится в ней. */
  inActions: boolean
  /** Клик от клавиатуры (Enter на ссылке имени): event.detail === 0. */
  keyboard: boolean
  /** Выделенный текст на странице в момент клика. */
  selectedText: string
}

/**
 * Открывает ли клик страницу узла строки (FAQ 8, 9, 17): не по кнопкам и диалогу
 * и не после протяжки мышью, которая выделила текст. Клавиатурный переход открывает всегда.
 */
export function rowClickOpens(click: RowClick): boolean {
  if (click.inActions) return false
  return click.keyboard || click.selectedText === ''
}
