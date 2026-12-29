<script lang="ts">
  import type { Progress } from '$client/mygo'
  import SteadyLabel from '$primitives/steady-label.svelte'
  import { Button } from '$primitives/ui/button'
  import type { ButtonProps } from '$primitives/ui/button'
  import { progressOf } from './apps.svelte'
  import type { Apps, Entry } from './apps.svelte'
  import './upgrade-button.css'

  const labels = {
    download: 'Downloading',
    install: 'Installing',
    waiting: 'Installing'
  } as const satisfies Record<Progress['stage'], string>

  let {
    apps,
    entry,
    variant = 'secondary',
    size
  }: { apps: Apps; entry: Entry } & Pick<ButtonProps, 'variant' | 'size'> = $props()

  const progress = $derived(progressOf(entry))
  const percent = $derived(progress?.stage === 'download' ? progress.percent : undefined)
</script>

<Button {variant} {size} disabled={!apps.canUpgrade(entry)} onclick={() => apps.upgrade([entry])}>
  <span class={{ downloading: percent !== undefined }} style:--progress="{percent ?? 0}%">
    <SteadyLabel
      labels={['Upgrade', 'Downloading', 'Installing']}
      current={progress ? labels[progress.stage] : 'Upgrade'}
    />
  </span>
</Button>
