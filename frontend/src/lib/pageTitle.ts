import { isVirtual, type TreeNode } from './tree'

/** Заголовок вкладки (FAQ 12): имя страницы и её родители через « — », без «Maker». */
export const HOME_TITLE = 'Сервисы'

/**
 * Раздел («Таблицы», «Контроллеры») попадает в заголовок, только если это сама страница
 * или её прямой родитель (FAQ 25).
 */
export function pageTitle(node: TreeNode | null): string {
  if (!node) return HOME_TITLE
  const parts: string[] = []
  for (let n: TreeNode | null = node; n; n = n.parent) {
    if (!isVirtual(n.kind) || n === node || n === node.parent) parts.push(n.name)
  }
  return parts.join(' — ')
}
