import { fs } from '../fs'
import { corrupt } from './reader'
import type { Reader } from './reader'

function offtin(buffer: Buffer, offset: number): number {
  const raw = buffer.readBigUInt64LE(offset)
  const magnitude = Number(raw & 0x7f_ff_ff_ff_ff_ff_ff_ffn)

  return raw >> 63n ? -magnitude : magnitude
}

// Sparkle's BSDIFN40 variant of bsdiff leaves its blocks uncompressed, and the whole diff block
// comes before the extra block, so the patched file fills over two passes.
export async function bspatch(
  reader: Reader,
  length: number,
  source: string,
  path: string
): Promise<void> {
  const header = await reader.read(32)
  const controlLength = offtin(header, 8)
  const size = offtin(header, 24)

  if (header.toString('latin1', 0, 8) !== 'BSDIFN40' || 32 + controlLength + size !== length) {
    throw corrupt()
  }

  const control = await reader.read(controlLength)
  const steps: Array<{ at: number; add: number; copy: number; from: number }> = []

  for (let offset = 0, at = 0, from = 0; at < size; offset += 24) {
    const add = offtin(control, offset)
    const copy = offtin(control, offset + 8)

    steps.push({ at, add, copy, from })
    at += add + copy
    from += add + offtin(control, offset + 16)
  }

  const old = await fs.readFile(source)
  const patched = Buffer.alloc(size)
  const before = new DataView(old.buffer, old.byteOffset, old.length)
  const after = new DataView(patched.buffer, patched.byteOffset, patched.length)

  for (const { at, add, from } of steps) {
    await reader.fill(patched.subarray(at, at + add))

    const shift = at - from
    const end = Math.min(from + add, old.length)

    for (let index = Math.max(from, 0); index < end; index++) {
      after.setUint8(index + shift, after.getUint8(index + shift) + before.getUint8(index))
    }
  }

  for (const { at, add, copy } of steps) {
    await reader.fill(patched.subarray(at + add, at + add + copy))
  }

  await fs.writeFile(path, patched, { flag: 'wx' })
}
