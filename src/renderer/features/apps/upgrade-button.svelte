<script lang="ts" module>
  import type { Progress } from '$client/mygo'

  const labels = {
    download: 'Downloading',
    install: 'Installing',
    waiting: 'Installing'
  } satisfies Record<Progress['stage'], string>
</script>

<script lang="ts">
  import SteadyLabel from '$primitives/steady-label.svelte'
  import { Button } from '$primitives/ui/button'
  import type { ButtonSize, ButtonVariant } from '$primitives/ui/button'
  import { progressOf } from './apps.svelte'
  import type { Apps, Entry } from './apps.svelte'
  import './upgrade-button.css'

  let {
    apps,
    entry,
    variant = 'secondary',
    size
  }: { apps: Apps; entry: Entry; variant?: ButtonVariant; size?: ButtonSize } = $props()

  const progress = $derived(progressOf(entry))
</script>

<Button {variant} {size} disabled={!apps.canUpgrade(entry)} onclick={() => apps.upgrade([entry])}>
  <span data-progress={progress?.stage === 'download' ? progress.percent : undefined}>
    <SteadyLabel
      labels={['Upgrade', 'Downloading', 'Installing']}
      current={progress ? labels[progress.stage] : 'Upgrade'}
    />
  </span>
</Button>
