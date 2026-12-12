export type ConfirmAction = 'confirm' | 'cancel' | null

export function confirmKey(
  key: string,
  ready: boolean,
  onButton: boolean,
  composing = false,
  busy = false,
  repeat = false,
): ConfirmAction {
  if (busy) return null
  if (key === 'Escape') return 'cancel'
  if (key === 'Enter' && !onButton && !composing && !repeat) return ready ? 'confirm' : null

  return null
}
