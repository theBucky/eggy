import fc from 'fast-check'
import { expect, test } from 'vitest'
import { collapse, expand, expansionOf } from './expansion'

const minWidth = 1150
const area = { x: -500, y: 25, width: 2560, height: 1400 }

const window = fc.integer({ min: minWidth, max: area.width }).chain((width) =>
  fc.record({
    x: fc.integer({ min: area.x, max: area.x + area.width - width }),
    y: fc.constant(100),
    width: fc.constant(width),
    height: fc.constant(760)
  })
)

test('expanding takes the room it asks for, up to the whole display, and stays on it', () => {
  fc.assert(
    fc.property(window, fc.nat(1500), (bounds, wanted) => {
      const grown = expand(bounds, expansionOf(bounds, area, wanted))

      expect(grown.width).toBe(Math.min(bounds.width + wanted, area.width))
      expect(grown.x).toBeGreaterThanOrEqual(area.x)
      expect(grown.x + grown.width).toBeLessThanOrEqual(area.x + area.width)
    })
  )
})

test('collapsing undoes an expansion', () => {
  fc.assert(
    fc.property(window, fc.nat(1500), (bounds, wanted) => {
      const expansion = expansionOf(bounds, area, wanted)

      expect(collapse(expand(bounds, expansion), expansion, minWidth)).toEqual(bounds)
    })
  )
})

test('expanding moves left only by what the right side lacks', () => {
  const bounds = { x: 900, y: 100, width: 1150, height: 760 }

  expect(expansionOf(bounds, area, 400)).toEqual({ width: 400, shift: 390 })
})

test('collapsing a window that was narrowed since keeps the minimum width', () => {
  const narrowed = { x: 0, y: 100, width: 1200, height: 760 }

  expect(collapse(narrowed, { width: 400, shift: 400 }, minWidth)).toEqual({
    x: 50,
    y: 100,
    width: 1150,
    height: 760
  })
})
