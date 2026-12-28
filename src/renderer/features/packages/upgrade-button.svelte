<script lang="ts">
  import SteadyLabel from '$primitives/steady-label.svelte'
  import { Button } from '$primitives/ui/button'
  import type { ButtonSize, ButtonVariant } from '$primitives/ui/button'
  import type { Entry, Packages } from './packages.svelte'

  let {
    packages,
    entry,
    variant = 'secondary',
    size
  }: { packages: Packages; entry: Entry; variant?: ButtonVariant; size?: ButtonSize } = $props()

  const current = $derived.by(() => {
    if (entry.task?.status === 'queued') {
      return 'Queued'
    }

    return entry.task?.status === 'running' ? 'Upgrading' : 'Upgrade'
  })
</script>

<Button
  {variant}
  {size}
  disabled={!packages.canUpgrade(entry)}
  onclick={() => packages.upgrade([entry])}
>
  <SteadyLabel labels={['Upgrade', 'Queued', 'Upgrading']} {current} />
</Button>
