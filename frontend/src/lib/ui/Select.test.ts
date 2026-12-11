import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import Select from './Select.svelte'

function html(props: Record<string, unknown>): string {
  return render(Select, { props: { options: ['user', 'post'], ...props } as never }).body
}

describe('Select', () => {
  it('значения нет в вариантах — скрытый недоступный вариант с подсказкой', () => {
    const body = html({ value: '', placeholder: '— выберите —' })
    expect(body).toMatch(/<option value="" disabled(="")? hidden(="")?[^>]*>— выберите —</)
    expect(body.match(/<option/g)).toHaveLength(3)
  })

  it('значение есть в вариантах — выбрано, скрытого варианта нет', () => {
    const body = html({ value: 'post' })
    expect(body).not.toContain('hidden')
    expect(body.match(/<option/g)).toHaveLength(2)
    expect(body).toMatch(/<option value="post"[^>]*selected/)
  })

  it('подпись варианта, aria-label и жёлтая рамка missing', () => {
    const body = html({ value: 'user', label: 'FK-таблица', missing: true, optionLabel: (o: string) => o.toUpperCase() })
    expect(body).toMatch(/<option value="user"[^>]*>USER</)
    expect(body).toContain('aria-label="FK-таблица"')
    expect(body).toMatch(/<select[^>]*class="[^"]*\bmissing\b/)
  })
})
