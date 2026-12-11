export function nameInput(defaultName: boolean, name: string): string {
  return defaultName ? '' : name
}

export function namePlaceholder(defaultName: boolean, name: string): string {
  return defaultName ? name : ''
}

export function hasRenameValue(name: string): boolean {
  return name !== ''
}

export function hasNameEdit(defaultName: boolean, value: string): boolean {
  return !(defaultName && value === '')
}
