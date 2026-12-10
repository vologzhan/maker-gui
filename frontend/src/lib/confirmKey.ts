/** Действие окна подтверждения по клавише: confirm, cancel или null (клавиша не его). */
export type ConfirmAction = 'confirm' | 'cancel' | null

/**
 * Escape — отмена. Enter — подтверждение, если оно доступно (имя введено). Enter на кнопке
 * окна остаётся кнопке: «Отмена» отменяет, а не удаляет. Enter во время набора (IME) пропускается.
 */
export function confirmKey(key: string, ready: boolean, onButton: boolean, composing = false): ConfirmAction {
  if (key === 'Escape') return 'cancel'
  if (key === 'Enter' && !onButton && !composing) return ready ? 'confirm' : null

  return null
}
