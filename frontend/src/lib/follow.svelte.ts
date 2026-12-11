import { followed, type FollowRule } from './follow'

/**
 * Зависимое поле на странице: источник и цель — сохранённые значения узла, ввод в поле источника
 * (ещё не сохранённый) сразу пересчитывает цель по общему правилу. Ввод помнит, от каких данных
 * узла он начат: пришли другие (сохранено, перечитано дерево) — ввод больше не учитывается.
 */
export function follower(rule: FollowRule, source: () => string, target: () => string) {
  let typed = $state<{ source: string; target: string; value: string } | null>(null)
  return {
    /** Значение зависимого поля с учётом ввода в источник. */
    get target(): string {
      const fresh = typed !== null && typed.source === source() && typed.target === target()
      return fresh ? followed(rule, source(), target(), typed!.value) : target()
    },
    /** Ввод в поле источника. */
    input(value: string): void {
      typed = { source: source(), target: target(), value }
    },
  }
}
