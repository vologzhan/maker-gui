import { addLabel } from './labels'
import { HTTP_METHODS } from './panel/requests'
import { CONTROLLER_PATH, ENDPOINT_PATH, followed, type FollowRule } from './follow'
import type { TreeNode } from './tree'

/** Что создаётся внутри узла дерева (TASK 3, №5): m2m — таблица-связка many-to-many. */
export type NodeCreateKind = 'controller' | 'endpoint' | 'entity' | 'm2m'

/** Все виды окна: сервис (№20) — единственный без якоря в дереве. */
export type CreateKind = NodeCreateKind | 'service'

/**
 * Запрос на создание. Внутри узла — вид и якорь: controller и entity — раздел, endpoint — контроллер,
 * m2m — раздел таблиц. Сервис — шаблоны дерева, из которых выбирается шаблон.
 */
export type CreateRequest = { kind: 'service'; templates: string[] } | { kind: NodeCreateKind; anchor: TreeNode }

/** Значения формы окна: каждый вид пользуется своими полями (№4, №16, №18, №20). */
export type CreateValues = { name: string; path: string; method: string; links: [string, string]; template: string }

export type CreateField = 'name' | 'path' | 'method' | 'links' | 'template'

/** Обязательные поля вида — единственное место: им пользуются и «Создать», и Enter. */
const REQUIRED: Record<CreateKind, CreateField[]> = {
  controller: ['name', 'path'],
  endpoint: ['name', 'method'],
  entity: ['name'],
  m2m: ['name', 'links'],
  service: ['name', 'template'],
}

/** Новое окно: имя и путь пустые, метод GET (№16), шаблон сервиса — первый из списка (№20). */
export function emptyValues(templates: string[] = []): CreateValues {
  return { name: '', path: '', method: HTTP_METHODS[0], links: ['', ''], template: templates[0] ?? '' }
}

/** Поля, которые следуют за именем: то же правило, что на странице узла. */
const FOLLOWS: Partial<Record<CreateKind, FollowRule>> = { controller: CONTROLLER_PATH, endpoint: ENDPOINT_PATH }

/** Ввод имени в окне: зависимый путь пересчитывается сразу (общее правило follow.ts). */
export function withName(kind: CreateKind, values: CreateValues, name: string): CreateValues {
  const rule = FOLLOWS[kind]
  return { ...values, name, path: rule ? followed(rule, values.name, values.path, name) : values.path }
}

function filled(field: CreateField, values: CreateValues): boolean {
  if (field === 'links') return values.links.every((link) => link !== '')
  return values[field].trim() !== ''
}

/** Незаполненные обязательные поля: фронт проверяет только непустоту, формат — бэкенд (№16). */
export function missingFields(kind: CreateKind, values: CreateValues): CreateField[] {
  return REQUIRED[kind].filter((field) => !filled(field, values))
}

export function isReady(kind: CreateKind, values: CreateValues): boolean {
  return missingFields(kind, values).length === 0
}

export function createTitle(kind: CreateKind): string {
  return kind === 'm2m' ? 'Связь many-to-many' : addLabel(kind)
}

/** Таблицы раздела, из которых выбираются две для связки: записанные таблицы сервиса. */
export function linkTableOptions(anchor: TreeNode): string[] {
  return anchor.children.filter((n) => n.kind === 'entity' && !n.draft).map((n) => n.name)
}
