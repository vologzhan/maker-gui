import type { CreateRequest } from './createDialog'

export const createDialog = $state<{ request: CreateRequest | null }>({ request: null })
