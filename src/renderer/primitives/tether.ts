import type { Tooltip } from 'bits-ui'
import { createContext } from 'svelte'

export const [getTether, setTether] = createContext<Tooltip.Tether<string>>()
