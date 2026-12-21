import type { Rectangle } from 'electron'

export type Expansion = { width: number; shift: number }

// Grows to the right, then to the left once the right side of the display is used up.
export function expansionOf(bounds: Rectangle, area: Rectangle, width: number): Expansion {
  const right = Math.max(area.x + area.width - (bounds.x + bounds.width), 0)
  const left = Math.max(bounds.x - area.x, 0)
  const grown = Math.min(width, right + left)

  return { width: grown, shift: Math.max(grown - right, 0) }
}

export function expand(bounds: Rectangle, { width, shift }: Expansion): Rectangle {
  return { ...bounds, x: bounds.x - shift, width: bounds.width + width }
}

export function collapse(bounds: Rectangle, expansion: Expansion, minWidth: number): Rectangle {
  const width = Math.min(expansion.width, bounds.width - minWidth)
  const shift = Math.min(expansion.shift, width)

  return { ...bounds, x: bounds.x + shift, width: bounds.width - width }
}
