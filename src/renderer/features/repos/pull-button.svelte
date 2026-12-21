<script lang="ts" module>
  import type { PullCommand } from '$shared/repos'

  const labels = {
    pull: { idle: 'Pull', running: 'Pulling' },
    rebase: { idle: 'Rebase and pull', running: 'Rebasing' }
  } satisfies Record<PullCommand, { idle: string; running: string }>
</script>

<script lang="ts">
  import { Button } from '$primitives/ui/button'
  import type { ButtonVariant } from '$primitives/ui/button'
  import { pendingPull } from './repos.svelte'
  import type { Entry, Repos } from './repos.svelte'

  let {
    repos,
    entry,
    command,
    variant
  }: { repos: Repos; entry: Entry; command: PullCommand; variant?: ButtonVariant } = $props()
</script>

<Button
  {variant}
  disabled={!repos.canUpgrade(entry)}
  onclick={() => repos.upgrade([entry], command)}
>
  {#if pendingPull(entry) !== command}
    {labels[command].idle}
  {:else if entry.task?.status === 'queued'}
    Queued
  {:else}
    {labels[command].running}
  {/if}
</Button>
