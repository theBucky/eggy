import { z } from 'zod'
import type { Package } from '$shared/packages'

function stateOf({ pinned, outdated }: { pinned: boolean; outdated: boolean }): Package['state'] {
  if (pinned) {
    return 'pinned'
  }

  return outdated ? 'outdated' : 'current'
}

const Keg = z.object({ version: z.string(), installed_on_request: z.boolean() })

const Formula = z
  .object({
    name: z.string(),
    full_name: z.string(),
    tap: z.string().nullable(),
    desc: z.string().nullable(),
    homepage: z.string().nullable(),
    versions: z.object({ stable: z.string().nullable() }),
    revision: z.number(),
    installed: z.tuple([Keg], Keg),
    linked_keg: z.string().nullable(),
    pinned: z.boolean(),
    outdated: z.boolean()
  })
  .transform((formula): Package => {
    const { stable } = formula.versions
    const [oldest, ...newer] = formula.installed
    const version = formula.linked_keg ?? (newer.at(-1) ?? oldest).version
    const revision = formula.revision > 0 ? `_${formula.revision}` : ''

    return {
      kind: 'formula',
      name: formula.name,
      fullName: formula.full_name,
      description: formula.desc ?? undefined,
      homepage: formula.homepage ?? undefined,
      tap: formula.tap ?? undefined,
      version,
      latest: stable === null ? version : stable + revision,
      requested: formula.installed.some((keg) => keg.installed_on_request),
      state: stateOf(formula)
    }
  })

const Cask = z
  .object({
    token: z.string(),
    full_token: z.string(),
    tap: z.string().nullable(),
    desc: z.string().nullable(),
    homepage: z.string().nullable(),
    version: z.string(),
    installed: z.string(),
    pinned: z.boolean().default(false),
    outdated: z.boolean()
  })
  .transform((cask): Package => ({
    kind: 'cask',
    name: cask.token,
    fullName: cask.full_token,
    description: cask.desc ?? undefined,
    homepage: cask.homepage ?? undefined,
    tap: cask.tap ?? undefined,
    version: cask.installed,
    latest: cask.version,
    requested: true,
    state: stateOf(cask)
  }))

const Info = z.object({ formulae: z.array(Formula), casks: z.array(Cask) })

export function parseInventory(json: string): Array<Package> {
  const info = Info.safeParse(JSON.parse(json))

  if (!info.success) {
    throw new Error('brew described its packages in an unexpected shape.')
  }

  const { formulae, casks } = info.data

  return [...formulae, ...casks].toSorted((a, b) => a.name.localeCompare(b.name))
}
