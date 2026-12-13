import { describe, expect, it } from 'vitest'

const files = import.meta.glob<string>('../**/*.svelte', { query: '?raw', import: 'default', eager: true })

function sources(): { file: string; text: string }[] {
  return Object.entries(files).map(([file, text]) => ({ file: file.split('/').pop() ?? file, text }))
}

describe('поля узлов: один вид на странице и в списках', () => {
  it('жирность полей ввода нигде не переопределяется', () => {
    const bold = sources().filter(({ text }) => /(input|select)[^{}]*\{[^}]*font-weight/.test(text.split('<style>')[1] ?? ''))
    expect(sources().length).toBeGreaterThan(0)
    expect(bold.map(({ file }) => file)).toEqual([])
  })

  it('метод endpoint сохраняется только через MethodField', () => {
    const own = sources().filter(({ text }) => text.includes('httpMethod('))
    expect(own.map(({ file }) => file)).toEqual(['MethodField.svelte'])
  })

  it('поля контроллера сохраняются только через ControllerFields', () => {
    const own = sources().filter(({ text }) => text.includes('controllerUpdate('))
    expect(own.map(({ file }) => file)).toEqual(['ControllerFields.svelte'])
  })
})
