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

type Fields = Record<string, unknown>

export async function call<T = unknown>(method: string, path: string, req: object = {}): Promise<T> {
  const verb = method.toUpperCase()
  const fields: Fields = { ...(req as Fields) }

  const url = path.replace(/:(\w+)/g, (_, name: string) => {
    if (!(name in fields)) throw new Error(`нет поля ${name} для ${path}`)
    const value = encodeURIComponent(String(fields[name]))
    delete fields[name]
    return value
  })

  let target = url
  let body: string | undefined
  if (verb === 'GET') {
    const query = new URLSearchParams()
    for (const [key, value] of Object.entries(fields)) {
      if (value === undefined || value === null) continue
      query.append(key, String(value))
    }
    const qs = query.toString()
    if (qs) target = `${url}?${qs}`
  } else {
    body = JSON.stringify(fields)
  }

  const res = await fetch(target, {
    method: verb,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body,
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
