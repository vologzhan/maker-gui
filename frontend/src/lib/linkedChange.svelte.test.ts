import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LinkView } from './ui/ChoiceList.svelte'
import { cancelLinked, confirmLinked, linkedChange, markLinkedGone, openLinked, setLinkChoices } from './linkedChange.svelte'
import { TEXT } from './dictionary'

const link = (id: string, actions = ['unlink', 'delete']): LinkView => ({
  id, text: id, cells: [{ caption: '', value: id }], marks: [], kind: 'table', actions, default: 'unlink', causes: ['root'], owner: null,
})

const first = { version: 'v1', links: [link('a'), link('b')] }

beforeEach(() => {
  if (linkedChange.active) cancelLinked()
})

describe('linkedChange: одно окно', () => {
  it('новый список в ответе не закрывает окно, выбор сохраняется у оставшихся строк', async () => {
    const submit = vi.fn().mockResolvedValueOnce({ version: 'v2', links: [link('b')] }).mockResolvedValueOnce(null)
    const saved = openLinked({ title: 't', text: 'x', confirmLabel: 'Delete', linked: first, submit })
    setLinkChoices({ a: 'delete', b: 'delete' })
    await confirmLinked()
    expect(submit).toHaveBeenCalledWith('v1', [{ id: 'a', action: 'delete' }, { id: 'b', action: 'delete' }])
    expect(linkedChange.active).not.toBeNull()
    expect(linkedChange.active?.version).toBe('v2')
    expect(linkedChange.active?.links.map((l) => l.id)).toEqual(['b'])
    expect(linkedChange.active?.choices).toEqual({ b: 'delete' })
    expect(linkedChange.active?.error).toBe(TEXT.linksChanged)
    await confirmLinked()
    await expect(saved).resolves.toBe(true)
    expect(linkedChange.active).toBeNull()
  })

  it('новый список приносит новые тексты и предупреждение; без предупреждения прежнее снимается', async () => {
    const texts = { title: 't2', text: 'x2', warning: 'values will be lost' }
    const submit = vi.fn()
      .mockResolvedValueOnce({ version: 'v2', links: [link('b')], texts })
      .mockResolvedValueOnce({ version: 'v3', links: [link('b')], texts: { title: 't3', text: 'x3' } })
    void openLinked({ title: 't', text: 'x', confirmLabel: 'Change', linked: first, submit })
    await confirmLinked()
    expect(linkedChange.active).toMatchObject(texts)
    await confirmLinked()
    expect(linkedChange.active).toMatchObject({ title: 't3', text: 'x3', warning: '' })
  })

  it('Cancel не отправляет запрос и возвращает «отменено»', async () => {
    const submit = vi.fn()
    const saved = openLinked({ title: 't', text: 'x', confirmLabel: 'Delete', linked: first, submit })
    cancelLinked()
    await expect(saved).resolves.toBe(false)
    expect(submit).not.toHaveBeenCalled()
  })

  it('ошибка оставляет окно и выбор', async () => {
    const submit = vi.fn().mockRejectedValue(new Error('boom'))
    openLinked({ title: 't', text: 'x', confirmLabel: 'Delete', linked: first, submit })
    setLinkChoices({ a: 'delete' })
    await confirmLinked()
    expect(linkedChange.active?.error).toBe('boom')
    expect(linkedChange.active?.choices).toEqual({ a: 'delete' })
    expect(linkedChange.active?.busy).toBe(false)
  })

  it('без списка — сразу запрос; после потери записи подтверждение заблокировано, Cancel работает', async () => {
    const submit = vi.fn().mockResolvedValue(null)
    const saved = openLinked({ title: 't', text: 'x', confirmLabel: 'Delete', linked: null, submit })
    markLinkedGone()
    await confirmLinked()
    expect(submit).not.toHaveBeenCalled()
    cancelLinked()
    await expect(saved).resolves.toBe(false)
  })
})
