const SNAKE = /^[a-z][a-z0-9]*(_[a-z0-9]+)*$/

/** Сообщение об ошибке имени или null; правило совпадает с backend. */
export function nameError(value: string): string | null {
  if (value === '') return 'обязательно'
  if (!SNAKE.test(value)) return 'snake_case: a-z, 0-9, _'
  return null
}

/** Простое множественное число для подсказки (product → products, category → categories). */
export function pluralize(name: string): string {
  if (name === '') return ''
  if (/[^aeiou]y$/.test(name)) return name.slice(0, -1) + 'ies'
  if (/(s|x|z|ch|sh)$/.test(name)) return name + 'es'
  return name + 's'
}

export const kebab = (name: string) => name.replaceAll('_', '-')

/** snake_case → PascalCase: get_active → GetActive. */
export function pascal(name: string): string {
  return name
    .split(/[_-]/)
    .map((w) => (w ? w[0].toUpperCase() + w.slice(1) : ''))
    .join('')
}

const ROUTE_PATH = /^(\/[A-Za-z0-9_.*:-]*)*$/

/** Ошибка в пути маршрута или null. */
export function pathError(path: string): string | null {
  return ROUTE_PATH.test(path) ? null : 'путь пустой или вида /items/:id'
}
