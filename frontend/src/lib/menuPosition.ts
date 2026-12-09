export interface Point {
  x: number
  y: number
}

export interface Size {
  width: number
  height: number
}

/** Позиция контекстного меню: от точки клика, но не дальше правого и нижнего края окна и не левее и не выше нуля. */
export function menuPosition(click: Point, menu: Size, win: Size): Point {
  return {
    x: Math.max(0, Math.min(click.x, win.width - menu.width)),
    y: Math.max(0, Math.min(click.y, win.height - menu.height)),
  }
}
