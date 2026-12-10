/** Для тестов: плюс «+ <text>» с aria-label label в ряду ListAdd; -1 — нет такого плюса. */
export function listAddAt(html: string, label: string, text: string): number {
  const clean = html.replace(/<!--[\s\S]*?-->/g, '')
  const re = new RegExp(`<(?:div|li) class="list-add[^"]*">(?:(?!</(?:div|li)>)[\\s\\S])*?aria-label="${label}"[^>]*>(?:(?!</button>)[\\s\\S])*<span class="text[^"]*">${text}</span>`)
  const m = re.exec(clean)
  return m ? html.indexOf(`aria-label="${label}"`) : -1
}
