/** Ошибка ответа сервера: message из тела `{message}` и HTTP-статус. */
export class HttpError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message)
  }
}

type Fields = Record<string, unknown>

/**
 * Вызов API. Метод — как в записи шаблона (`Get`, `Put`, …), приводится к верхнему регистру.
 * `:param` в пути подставляется из одноимённого поля req; остальные поля для GET уходят
 * в query, для остальных методов — в JSON-тело.
 */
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
    try {
      const data = await res.json()
      if (data?.message) message = data.message
    } catch {
      // тело не JSON — оставляем статус
    }
    throw new HttpError(message, res.status)
  }

  const text = await res.text()
  return (text ? JSON.parse(text) : undefined) as T
}
