import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Select from './Select.svelte'

function html(props: Record<string, unknown>): string {
  return render(Select, { props: { options: ['user', 'post'], ...props } as never }).body
}

describe('Select', () => {
  it('значения нет в вариантах — скрытый недоступный пустой вариант', () => {
    const body = html({ value: '' })
    expect(body).toMatch(/<option value="" disabled(="")? hidden(="")?[^>]*><\/option>/)
    expect(body.match(/<option/g)).toHaveLength(3)
  })

  it('значение есть в вариантах — выбрано, скрытого варианта нет', () => {
    const body = html({ value: 'post' })
    expect(body).not.toContain('hidden')
    expect(body.match(/<option/g)).toHaveLength(2)
    expect(body).toMatch(/<option value="post"[^>]*selected/)
  })

  it('секции — недоступная строка с подписью и небольшим сдвигом вариантов, значение из секции выбрано', () => {
    const groups = [{ key: 'tables', label: 'Tables', options: [{ value: 't:user', label: 'user' }] }]
    const body = html({ options: undefined, groups, value: 't:user' })
    expect(body).toMatch(/<option value="group:tables" disabled[^>]*>Tables</)
    expect(body).not.toContain('optgroup')
    expect(body).toMatch(/<option value="t:user"[^>]*selected[^>]*>\u2002user</)
    expect(body).not.toContain('hidden')
  })

  it('подпись варианта, aria-label и красная рамка invalid', () => {
    const body = html({ value: 'user', label: 'FK table', invalid: true, optionLabel: (o: string) => o.toUpperCase() })
    expect(body).toMatch(/<option value="user"[^>]*>USER</)
    expect(body).toContain('aria-label="FK table"')
    expect(body).toMatch(/<select[^>]*class="[^"]*\binvalid\b/)
  })

  it('группы с одинаковым именем различаются ключом (id файла)', () => {
    const body = html({ value: 'b', groups: [{ key: 'f1', label: 'order', options: [{ value: 'a', label: 'A' }] }, { key: 'f2', label: 'order', options: [{ value: 'b', label: 'B' }] }] })
    expect(body).toContain('value="group:f1"')
    expect(body).toContain('value="group:f2"')
  })
})
