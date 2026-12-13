import { tick } from 'svelte'

export async function focusRow(key: string): Promise<void> {
  await tick()
  if (typeof document === 'undefined') return
  const input = document.querySelector<HTMLInputElement>(`[data-row="${CSS.escape(key)}"] input[type="text"]:not([disabled])`)
  input?.focus()
  input?.select()
}
