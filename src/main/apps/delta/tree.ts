import { createHash } from 'node:crypto'
import { join } from 'node:path'
import { crc32 } from 'node:zlib'
import { createReadStream, fs } from '../fs'
import type { Stats } from '../fs'

type Sum = {
  update: (data: Uint8Array) => void
  digest: () => Buffer
}

type Entry = {
  relative: string
  stats: Stats
  type: number
}

const fts = { directory: 1, file: 8, link: 12 } as const

function uint(value: number, bytes: 2 | 8): Buffer {
  const buffer = Buffer.alloc(bytes)

  if (bytes === 8) {
    buffer.writeBigUInt64LE(BigInt(value))
  } else {
    buffer.writeUInt16LE(value)
  }

  return buffer
}

function crcSum(): Sum {
  let value = 0

  return {
    update: (data) => {
      value = crc32(data, value)
    },
    digest: () => uint(value, 8)
  }
}

function typeOf(stats: Stats): number | undefined {
  if (stats.isDirectory()) {
    return fts.directory
  }

  if (stats.isFile()) {
    return fts.file
  }

  return stats.isSymbolicLink() ? fts.link : undefined
}

async function* walk(root: string, folder = ''): AsyncGenerator<Entry> {
  const names = await fs.readdir(join(root, folder), { encoding: 'buffer' })

  for (const name of names.sort((a, b) => a.compare(b))) {
    const relative = `${folder}/${name.toString()}`
    const stats = await fs.lstat(join(root, relative))
    const type = typeOf(stats)

    // Sparkle leaves out a custom folder icon.
    if (type !== undefined && relative !== '/Icon\r') {
      yield { relative, stats, type }
    }

    if (stats.isDirectory()) {
      yield* walk(root, relative)
    }
  }
}

export async function hashTree(root: string, version: number): Promise<Buffer> {
  const sum = (): Sum => (version >= 4 ? crcSum() : createHash('sha1'))
  const placeholder = version >= 4 ? Buffer.alloc(0) : Buffer.alloc(20, 0xdd)

  const recordOf = async ({ relative, stats, type }: Entry): Promise<Buffer> => {
    const path = join(root, relative)
    const contents = sum()

    if (type === fts.link) {
      contents.update(await fs.readlink(path, { encoding: 'buffer' }))
    } else if (type === fts.file) {
      if (version >= 4) {
        contents.update(uint(stats.size, 8))
      }

      const chunks: AsyncIterable<Buffer> = createReadStream(path, { highWaterMark: 1 << 20 })

      for await (const chunk of chunks) {
        contents.update(chunk)
      }
    }

    return Buffer.concat([
      type === fts.directory ? placeholder : contents.digest(),
      Buffer.from(relative.normalize('NFD')),
      uint(type, 2),
      uint(type === fts.link ? 0o755 : stats.mode & 0o7777, 2)
    ])
  }

  const entries = await Array.fromAsync(walk(root))
  const tree = sum()

  for (let start = 0; start < entries.length; start += 64) {
    const records = await Promise.all(entries.slice(start, start + 64).map(recordOf))

    tree.update(Buffer.concat(records))
  }

  return Buffer.concat([tree.digest()], 20)
}
