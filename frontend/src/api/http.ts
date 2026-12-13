export interface FieldError {
  name: string
  message: string
}

export class HttpError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly errors: FieldError[] = [],
  ) {
    super(message)
  }
}

export type Source = 'path' | 'query' | 'body' | 'none' | `header:${string}`

export type Sources<T> = { [K in keyof T]-?: Source }

const HEADER = 'header:'

function isFilled(value: unknown): boolean {
  return value !== undefined && value !== null
}

function toText(value: unknown): string {
  return typeof value === 'object' ? JSON.stringify(value) : String(value)
}

function toTexts(value: unknown): string[] {
  return Array.isArray(value) ? value.map(toText) : [toText(value)]
}

export async function call<T = unknown>(
  method: string,
  path: string,
  req: object = {},
  sources: Record<string, Source> = {},
): Promise<T> {
  const verb = method.toUpperCase()
  const params: Record<string, string> = {}
  const query = new URLSearchParams()
  const headers = new Headers()
  let body: Record<string, unknown> | undefined

  for (const [name, source] of Object.entries(sources)) {
    const value = (req as Record<string, unknown>)[name]
    if (source === 'body') {
      if (verb !== 'GET') body = { ...body, [name]: value }
      else if (isFilled(value)) throw new Error(`field ${name} is sent in body, but GET has no body: ${path}`)
      continue
    }
    if (!isFilled(value)) continue
    if (source === 'path') params[name] = toText(value)
    if (source === 'query') toTexts(value).forEach((text) => query.append(name, text))
    if (source.startsWith(HEADER)) toTexts(value).forEach((text) => headers.append(source.slice(HEADER.length), text))
  }

  const url = path.replace(/:(\w+)/g, (_, name: string) => {
    if (!(name in params)) throw new Error(`no field ${name} for ${path}`)
    return encodeURIComponent(params[name])
  })
  if (body) headers.set('Content-Type', 'application/json')

  const res = await fetch(query.size > 0 ? `${url}?${query}` : url, {
    method: verb,
    headers,
    body: body && JSON.stringify(body),
  })

  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`
    let errors: FieldError[] = []
    try {
      const data = await res.json()
      if (Array.isArray(data?.errors)) errors = data.errors as FieldError[]
      if (errors.length > 0) message = errors[0].message
      else if (data?.message) message = data.message
    } catch {
    }
    throw new HttpError(message, res.status, errors)
  }

  const text = await res.text()
  return (text ? JSON.parse(text) : undefined) as T
}
