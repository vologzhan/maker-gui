import type { TreeService } from '../api/response/tree'

/**
 * Имя по умолчанию: `base`, затем `base<sep>1`, `base<sep>2`… — первый свободный номер (FAQ 5).
 * Сервисы go — разделитель `-`, остальное — `_`.
 */
export function defaultName(existing: string[], base: string, sep = '_'): string {
  const taken = new Set(existing)
  if (!taken.has(base)) return base
  let n = 1
  while (taken.has(`${base}${sep}${n}`)) n++
  return `${base}${sep}${n}`
}

/**
 * Имена endpoint, среди которых должно быть уникально новое имя (FAQ 5):
 * при shared_types — весь сервис, иначе — только контроллер.
 */
export function endpointNames(service: TreeService, controllerId: string): string[] {
  const scope = service.shared_types
    ? service.controllers
    : service.controllers.filter((c) => c.id === controllerId)
  return scope.flatMap((c) => c.endpoints.map((e) => e.name))
}
