import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import DtoSelect from './DtoSelect.svelte'

const base = { label: 'Request', value: '', groups: [], target: { reason: 'нет Dto' }, onsave: async () => {} }

describe('DtoSelect у endpoint (замечание 4)', () => {
  it('с пунктом «None» пустое значение выбирается в select', () => {
    const body = render(DtoSelect, { props: { ...base, none: true } as never }).body
    expect(body).toMatch(/<option value=""[^>]*>None<\/option>/)
    expect(body).not.toMatch(/value="" disabled(="")? hidden/)
  })

  it('без пункта «None» пустой вариант скрыт и недоступен', () => {
    const body = render(DtoSelect, { props: base as never }).body
    expect(body).not.toMatch(/>None<\/option>/)
    expect(body).toMatch(/value="" disabled(="")? hidden/)
  })
})

describe('DtoSelect: «Review changes» при ошибке с confirm (шаг 7)', () => {
  const props = { label: 'Request', value: '', groups: [], target: { reason: 'none' } as const, onsave: async () => {} }

  it('ошибка с действием «Review changes» под полем', () => {
    const html = render(DtoSelect, { props: { ...props, message: 'Other services will change', review: true } as never }).body
    expect(html).toContain('Review changes')
  })

  it('без confirm действия нет', () => {
    const html = render(DtoSelect, { props: { ...props, message: 'Other services will change' } as never }).body
    expect(html).not.toContain('Review changes')
  })
})

