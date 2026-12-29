<script lang="ts">
  import type XIcon from '@lucide/svelte/icons/x'
  import { getTether } from './tether'
  import { Button } from './ui/button'
  import type { ButtonProps } from './ui/button'
  import { TooltipTrigger } from './ui/tooltip'

  let {
    label,
    icon: Icon,
    onclick
  }: {
    label: string
    icon: typeof XIcon
    onclick: ButtonProps['onclick']
  } = $props()

  const tether = getTether()
</script>

<TooltipTrigger {tether} payload={label}>
  {#snippet child({ props })}
    <Button {...props} variant="ghost" size="icon" aria-label={label} {onclick}>
      <Icon />
    </Button>
  {/snippet}
</TooltipTrigger>
