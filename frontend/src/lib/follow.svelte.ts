import { followed, type FollowRule } from './follow'

export function follower(rule: FollowRule, source: () => string, target: () => string) {
  let typed = $state<{ source: string; target: string; value: string } | null>(null)
  return {
    get target(): string {
      const fresh = typed !== null && typed.source === source() && typed.target === target()
      return fresh ? followed(rule, source(), target(), typed!.value) : target()
    },
    input(value: string): void {
      typed = { source: source(), target: target(), value }
    },
  }
}
