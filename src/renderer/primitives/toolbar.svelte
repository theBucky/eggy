<script lang="ts" module>
  import { Tooltip as TooltipPrimitive } from 'bits-ui'
  import { createContext } from 'svelte'

  const [getTether, setTether] = createContext<TooltipPrimitive.Tether<string>>()

  export { getTether }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Tooltip, TooltipContent } from './ui/tooltip'

  let { children }: { children: Snippet } = $props()

  const tether = setTether(TooltipPrimitive.createTether<string>())
</script>

{@render children()}
<Tooltip {tether}>
  {#snippet children({ payload })}
    <TooltipContent>{payload}</TooltipContent>
  {/snippet}
</Tooltip>
