import { httpMethod } from './requests'

const METHOD_COLORS: Record<string, string> = {
  GET: 'var(--method-get)',
  POST: 'var(--method-post)',
  PUT: 'var(--method-change)',
  PATCH: 'var(--method-change)',
  DELETE: 'var(--method-delete)',
}

/** Цвет метода HTTP в списках endpoint (CSS-переменная из app.css); прочие методы — серые. */
export function methodColor(method: string): string {
  return METHOD_COLORS[httpMethod(method)] ?? 'var(--method-other)'
}
