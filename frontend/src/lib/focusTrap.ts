const FOCUSABLE = 'button:not([disabled]), input:not([disabled]), select, textarea, a[href], [tabindex]:not([tabindex="-1"])'

export function nextIndex(count: number, current: number, shift: boolean): number {
  if (count === 0) return -1
  if (current < 0 || current >= count) return shift ? count - 1 : 0
  if (shift) return current === 0 ? count - 1 : current - 1

  return current === count - 1 ? 0 : current + 1
}

export type TabItem = { group: string | null; checked: boolean }

export function tabStops<T extends TabItem>(items: T[]): T[] {
  return items.filter((item) => {
    if (item.group === null) return true
    const group = items.filter((other) => other.group === item.group)
    return item === (group.find((other) => other.checked) ?? group[0])
  })
}

type Focusable = TabItem & { el: HTMLElement }

function focusable(el: HTMLElement): Focusable {
  const radio = el instanceof HTMLInputElement && el.type === 'radio'
  return { el, group: radio ? el.name : null, checked: radio && el.checked }
}

export function trapTab(root: HTMLElement, event: KeyboardEvent) {
  const items = [...root.querySelectorAll<HTMLElement>(FOCUSABLE)].map(focusable)
  const stops = tabStops(items)
  const active = items.find((item) => item.el === document.activeElement)
  const current = stops.findIndex((stop) => stop === active || (stop.group !== null && stop.group === active?.group))
  const next = nextIndex(stops.length, current, event.shiftKey)
  if (next < 0) return
  event.preventDefault()
  stops[next].el.focus()
}

let origin: HTMLElement | null = null

export async function returningFocus<T>(el: HTMLElement | null, run: () => Promise<T>): Promise<T> {
  origin = el
  try {
    return await run()
  } finally {
    if (origin === el) origin = null
  }
}

export function focusOrigin(): HTMLElement | null {
  const active = document.activeElement
  return active instanceof HTMLElement && active !== document.body ? active : origin
}

export function windowLostFocus(blurred: HTMLElement): boolean {
  return document.activeElement === blurred
}

const RESTORE_FRAMES = 60

export function focusWhenEnabled(el: HTMLElement | null, frames = RESTORE_FRAMES) {
  if (!el || !el.isConnected) return
  if (!el.matches(':disabled')) {
    el.focus()
    return
  }
  if (frames > 0) requestAnimationFrame(() => focusWhenEnabled(el, frames - 1))
}
