import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import SourceChecks from './SourceChecks.svelte'
import { NO_SOURCES } from '../fieldType'

describe('SourceChecks: ошибка имени заголовка (замечание 5)', () => {
  it('ошибка header выводится под полем Header', () => {
    const body = render(SourceChecks, {
      props: { sources: { ...NO_SOURCES, from_header: true }, header: 'Плохое имя', hint: 'User-Id', headerMessage: 'Header name is not valid', onsave: async () => {} } as never,
    }).body
    expect(body).toContain('Header name is not valid')
  })
})
