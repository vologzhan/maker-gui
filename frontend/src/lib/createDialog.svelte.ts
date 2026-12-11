import type { CreateRequest } from './createDialog'

/** Открытое окно создания (TASK 3): запрос на создание; null — окно закрыто. */
export const createDialog = $state<{ request: CreateRequest | null }>({ request: null })
