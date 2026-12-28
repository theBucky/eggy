<script lang="ts" module>
  import type { PullCommand } from '$client/mygo'

  const labels = {
    pull: { idle: 'Pull', running: 'Pulling' },
    rebase: { idle: 'Rebase and pull', running: 'Rebasing' }
  } satisfies Record<PullCommand, { idle: string; running: string }>
</script>

<script lang="ts">
  import SteadyLabel from '$primitives/steady-label.svelte'
  import { Button } from '$primitives/ui/button'
  import type { ButtonSize, ButtonVariant } from '$primitives/ui/button'
  import { pendingPull } from './repos.svelte'
  import type { Entry, Repos } from './repos.svelte'

  let {
    repos,
    entry,
    command,
    variant = 'secondary',
    size
  }: {
    repos: Repos
    entry: Entry
    command: PullCommand
    variant?: ButtonVariant
    size?: ButtonSize
  } = $props()

  const { idle, running } = $derived(labels[command])

  const current = $derived.by(() => {
    if (pendingPull(entry) !== command) {
      return idle
    }

    return entry.task?.status === 'queued' ? 'Queued' : running
  })
</script>

<Button
  {variant}
  {size}
  disabled={!repos.canUpgrade(entry)}
  onclick={() => repos.upgrade([entry], command)}
>
  <SteadyLabel labels={[idle, 'Queued', running]} {current} />
</Button>
