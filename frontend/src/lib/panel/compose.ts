import type { ServiceContainers } from '../../api/response/service'

/**
 * Блок контейнеров показывается у сервисов с docker-compose.yaml (FAQ 5).
 * Если статус не удалось получить (`failed`), блок тоже виден: там же ошибка и повтор.
 */
export function composeVisible(status: ServiceContainers | null, failed: boolean): boolean {
  return failed || status?.has_compose === true
}

/** Вывод неуспешной команды docker compose — текст ошибки, как у миграций (FAQ 5, 12). */
export function composeErrorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}
