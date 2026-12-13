export const NEW_DTO = '__new_dto__'

export function allowDtoPick(next: string, create: (() => void) | undefined): boolean {
  if (next !== NEW_DTO) return true
  create?.()
  return false
}
