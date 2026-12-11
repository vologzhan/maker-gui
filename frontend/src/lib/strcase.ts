const isLower = (ch: string) => ch >= 'a' && ch <= 'z'
const isUpper = (ch: string) => ch >= 'A' && ch <= 'Z'
const isDelimiter = (ch: string) => ch === '-' || ch === '_' || ch === ' ' || ch === '\t' || ch === '\n' || ch === '\r'

/**
 * kebab-case — порт KebabCase из github.com/stoewer/go-strcase, которым бэкенд выводит путь
 * контроллера: результат на фронте и на бэкенде совпадает символ в символ.
 */
export function toKebab(input: string): string {
  const s = [...input.trim()]
  let out = ''
  let prev = ''
  let curr = ''
  for (const next of [...s, '']) {
    if (isDelimiter(curr)) {
      if (!isDelimiter(prev)) out += '-'
    } else if (isUpper(curr)) {
      if (isLower(prev) || (isUpper(prev) && isLower(next))) out += '-'
      out += curr.toLowerCase()
    } else if (curr !== '') {
      out += curr
    }
    prev = curr
    curr = next
  }
  return out
}
