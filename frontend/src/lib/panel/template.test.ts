import { describe, expect, it } from 'vitest'
import type { TreeService } from '../../api/response/tree'
import { templateNeedsConfirm, templateOptions } from './template'

const svc = (draft: boolean, saved_name: string) => ({ draft, saved_name }) as TreeService

describe('смена шаблона сервиса', () => {
  it('подтверждение нужно записанному сервису, в том числе с незаписанными правками', () => {
    expect(templateNeedsConfirm(svc(false, 'shop'))).toBe(true)
    expect(templateNeedsConfirm(svc(true, 'shop'))).toBe(true)
    expect(templateNeedsConfirm(svc(true, ''))).toBe(false)
  })

  it('шаблон фиксированного сервиса есть в списке, хотя создать по нему нельзя', () => {
    expect(templateOptions(['go'], 'maker')).toEqual(['go', 'maker'])
    expect(templateOptions(['go', 'php'], 'go')).toEqual(['go', 'php'])
  })
})
