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
