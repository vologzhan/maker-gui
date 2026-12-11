export type ConfirmAction = 'confirm' | 'cancel' | null

export function confirmKey(key: string, ready: boolean, onButton: boolean, composing = false): ConfirmAction {
  if (key === 'Escape') return 'cancel'
  if (key === 'Enter' && !onButton && !composing) return ready ? 'confirm' : null

  return null
}
