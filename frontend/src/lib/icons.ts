/** Иконка: свой viewBox и путь в одной записи, чтобы путь нельзя было нарисовать не в своей системе координат. */
export type IconDef = { viewBox: string; d: string }

/**
 * Иконки inline SVG (FAQ 6, 12, 13).
 * trash, plus и tableLink (arrow-top-right-on-square) — Heroicons outline 24px, лицензия MIT (https://github.com/tailwindlabs/heroicons).
 * Copyright (c) Tailwind Labs, Inc. — MIT.
 * chevron и close — собственные, viewBox 16.
 */
export const icons = {
  chevron: { viewBox: '0 0 16 16', d: 'M6 4l4 4-4 4' },
  close: { viewBox: '0 0 16 16', d: 'M4 4l8 8M12 4l-8 8' },
  trash: {
    viewBox: '0 0 24 24',
    d: 'M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 00-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 00-7.5 0',
  },
  plus: { viewBox: '0 0 24 24', d: 'M12 4.5v15m7.5-7.5h-15' },
  tableLink: {
    viewBox: '0 0 24 24',
    d: 'M13.5 6H5.25A2.25 2.25 0 0 0 3 8.25v10.5A2.25 2.25 0 0 0 5.25 21h10.5A2.25 2.25 0 0 0 18 18.75V10.5m-10.5 6L21 3m0 0h-5.25M21 3v5.25',
  },
} as const satisfies Record<string, IconDef>
