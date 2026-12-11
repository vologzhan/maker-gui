export interface RowClick {
  inActions: boolean
  keyboard: boolean
  selectedText: string
}

export function rowClickOpens(click: RowClick): boolean {
  if (click.inActions) return false
  return click.keyboard || click.selectedText === ''
}
