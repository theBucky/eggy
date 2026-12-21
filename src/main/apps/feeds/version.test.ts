import fc from 'fast-check'
import { expect, test } from 'vitest'
import { compare } from './version'

const version = fc
  .tuple(
    fc.nat(99),
    fc.array(fc.constantFrom('0', '1', '9', '10', 'a', 'b', 'rc', '.', '-', ' ', '('), {
      maxLength: 8
    })
  )
  .map(([major, rest]) => `${major}${rest.join('')}`)
  .filter((text) => !text.includes('..'))

test('compare orders versions that start with a number consistently', () => {
  fc.assert(
    fc.property(version, version, version, (a, b, c) => {
      expect(compare(a, b) + compare(b, a)).toBe(0)

      if (compare(a, b) <= 0 && compare(b, c) <= 0) {
        expect(compare(a, c)).toBeLessThanOrEqual(0)
      }
    })
  )
})

test.for([
  ['1.0', '1.1'],
  ['0.9', '1.0a1'],
  ['1.0a1', '1.0b1'],
  ['1.0b', '1.0b2'],
  ['1.0b9', '1.0b10'],
  ['1.0b1', '1.0'],
  ['1.0rc', '1.0'],
  ['1.0', '1.0.1'],
  ['1.5.5', '1.5.6a1'],
  ['1.1.1b2', '1.1.2a1'],
  ['1.0 (1234)', '1.0 (1235)'],
  ['1.0b1 (1234)', '1.0 (1234)'],
  ['1.0b5 (1234)', '1.0.1b5 (1234)'],
  ['3.3 (5847)', '3.3.1b1 (5902)'],
  ['2.0.0.2429', '2.0.0.2430'],
  ['201210251627', '201211051041']
] as const)('compare ranks %s below %s, as Sparkle does', ([older, newer]) => {
  expect(compare(older, newer)).toBe(-1)
  expect(compare(newer, older)).toBe(1)
})

test.for([
  ['1.0', '1.0.0'],
  ['1', '1.0.0']
] as const)('compare treats %s and %s as equal', ([short, long]) => {
  expect(compare(short, long)).toBe(0)
})
