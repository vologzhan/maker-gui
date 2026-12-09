export const TABS = ['models', 'controllers', 'templates'] as const
export type Tab = (typeof TABS)[number]

/** Текущая вкладка и путь внутри неё: #/<tab>[/<path>]. */
export const route = $state<{ tab: Tab; path: string }>({ tab: 'models', path: '' })

function parse() {
  const hash = decodeURIComponent(location.hash.slice(1))
  const m = /^\/(models|controllers|templates)(?:\/(.*))?$/.exec(hash)
  route.tab = (m?.[1] as Tab | undefined) ?? 'models'
  route.path = m?.[2] ?? ''
}

export function navigate(tab: Tab, path = '') {
  location.hash = `/${tab}` + (path ? `/${encodeURIComponent(path)}` : '')
}

parse()
window.addEventListener('hashchange', parse)
