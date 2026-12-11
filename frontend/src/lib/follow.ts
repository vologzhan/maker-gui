import { toKebab } from './strcase'

/**
 * Поле, которое бэкенд выводит из другого (путь из имени). Одно правило на окно создания и на страницы:
 * фронт показывает выведенное значение сразу при вводе, как его потом сохранит бэкенд.
 */
export interface FollowRule {
  /** Значение по умолчанию из источника — как на бэкенде. */
  derive: (source: string) => string
  /** Пустое значение тоже следует за источником: бэкенд подставляет вместо него выведенное. */
  emptyFollows: boolean
}

/** Путь контроллера: defaultControllerPath на бэкенде; пустой путь бэкенд заменяет выведенным. */
export const CONTROLLER_PATH: FollowRule = {
  derive: (name) => (name.trim() === '' ? '' : '/api/' + toKebab(name)),
  emptyFollows: true,
}

/** Путь endpoint: defaultEndpointPath на бэкенде; пустой путь — свой (адрес самого контроллера, FAQ 26). */
export const ENDPOINT_PATH: FollowRule = {
  derive: (name) => '/' + toKebab(name),
  emptyFollows: false,
}

/**
 * Значение зависимого поля после смены источника — followPath бэкенда (FAQ 15): выведенное из прежнего
 * источника пересчитывается, заданное вручную сохраняется.
 */
export function followed(rule: FollowRule, oldSource: string, oldTarget: string, newSource: string): string {
  const follows = oldTarget === rule.derive(oldSource) || (rule.emptyFollows && oldTarget === '')
  return follows ? rule.derive(newSource) : oldTarget
}
