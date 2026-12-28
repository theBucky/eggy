<script lang="ts">
  import type XIcon from '@lucide/svelte/icons/x'
  import { getTether } from './toolbar.svelte'
  import { Button } from './ui/button'
  import type { ButtonSize } from './ui/button'
  import { Spinner } from './ui/spinner'
  import { TooltipTrigger } from './ui/tooltip'

  let {
    label,
    icon: Icon,
    size = 'icon',
    busy = false,
    disabled = false,
    onclick
  }: {
    label: string
    icon: typeof XIcon
    size?: ButtonSize
    busy?: boolean
    disabled?: boolean
    onclick: () => void
  } = $props()

  const tether = getTether()
</script>

<TooltipTrigger {tether} payload={label}>
  {#snippet child({ props })}
    <Button {...props} variant="ghost" {size} aria-label={label} {disabled} {onclick}>
      {#if busy}
        <Spinner />
      {:else}
        <Icon />
      {/if}
    </Button>
  {/snippet}
</TooltipTrigger>
