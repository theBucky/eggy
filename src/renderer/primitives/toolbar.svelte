<script lang="ts">
  import { Tooltip as TooltipPrimitive } from 'bits-ui'
  import type { Snippet } from 'svelte'
  import { setTether } from './tether'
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
