import { toKebab } from './strcase'

export interface FollowRule {
  derive: (source: string) => string
  emptyFollows: boolean
}

export const CONTROLLER_PATH: FollowRule = {
  derive: (name) => (name.trim() === '' ? '' : '/api/' + toKebab(name)),
  emptyFollows: true,
}

export const ENDPOINT_PATH: FollowRule = {
  derive: (name) => '/' + toKebab(name),
  emptyFollows: false,
}

export function followed(rule: FollowRule, oldSource: string, oldTarget: string, newSource: string): string {
  const follows = oldTarget === rule.derive(oldSource) || (rule.emptyFollows && oldTarget === '')
  return follows ? rule.derive(newSource) : oldTarget
}
