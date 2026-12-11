/**
 * Значение поля имени (FAQ 4): у узла с default_name поле пустое, в дереве остаётся само имя.
 */
export function nameInput(defaultName: boolean, name: string): string {
  return defaultName ? '' : name
}

/** Подсказка в пустом поле имени: имя по умолчанию видно серым, значение поля остаётся пустым. */
export function namePlaceholder(defaultName: boolean, name: string): string {
  return defaultName ? name : ''
}

/**
 * Inline-переименование в дереве (№21): пустое имя — отмена, запрос не уходит.
 */
export function hasRenameValue(name: string): boolean {
  return name !== ''
}

/**
 * Есть ли правка имени (FAQ 4): пустое поле у узла с default_name — не правка, запрос не уходит.
 * У узла с обычным именем пустое значение — правка: бэкенд подберёт имя по умолчанию.
 */
export function hasNameEdit(defaultName: boolean, value: string): boolean {
  return !(defaultName && value === '')
}
