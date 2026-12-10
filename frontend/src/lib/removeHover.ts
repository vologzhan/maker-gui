/** Корзина (кнопка удаления IconButton variant="danger") — цель события или её предок. */
export function isRemoveTarget(target: EventTarget | null): boolean {
  const el = target as Partial<Element> | null
  return typeof el?.closest === 'function' && el.closest('.icon-button.danger') !== null
}
