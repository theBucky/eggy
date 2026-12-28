<script lang="ts">
  import { onMount } from 'svelte'
  import LockIcon from '@lucide/svelte/icons/lock'
  import { OptimizeService } from '$client/mygo'
  import type { Task, Update } from '$client/mygo'
  import { plural } from '$primitives/english'
  import { clauses, duration } from '$primitives/format'
  import ListCard from '$primitives/list-card.svelte'
  import MetaList from '$primitives/meta-list.svelte'
  import Page from '$primitives/page.svelte'
  import SteadyLabel from '$primitives/steady-label.svelte'
  import { Button } from '$primitives/ui/button'
  import { Item, ItemActions, ItemContent, ItemDescription, ItemTitle } from '$primitives/ui/item'
  import { CATALOG, GROUPS, TASKS } from './catalog'
  import type { Optimizer } from './optimizer.svelte'

  const TONES: Partial<Record<Update['status'], string>> = {
    attention: 'text-warning',
    failed: 'text-destructive'
  }

  const gibibytes = new Intl.NumberFormat('en', { maximumFractionDigits: 1 })
  const gigabytes = new Intl.NumberFormat('en', { maximumFractionDigits: 0 })

  let { optimizer }: { optimizer: Optimizer } = $props()

  onMount(() => {
    optimizer.inspect()
  })

  const tally = $derived(Map.groupBy(optimizer.outcomes, ({ status }) => status))

  function count(status: Update['status']): number {
    return tally.get(status)?.length ?? 0
  }

  const headline = $derived.by(() => {
    if (optimizer.running) {
      return 'Optimizing'
    }

    const applied = count('applied')

    if (applied > 0) {
      return `Applied ${plural(applied, 'optimization', 'optimizations')}`
    }

    if (optimizer.outcomes.length === 0) {
      return 'Not optimized yet'
    }

    return optimizer.outcomes.every(
      ({ status }) => status === 'unchanged' || status === 'unavailable'
    )
      ? 'Nothing to optimize'
      : 'Nothing applied'
  })

  const summary = $derived.by(() => {
    if (optimizer.running) {
      return `${optimizer.done} of ${optimizer.batch.length} done`
    }

    if (optimizer.outcomes.length === 0) {
      return `${TASKS.length} maintenance tasks, ${TASKS.filter(({ privileged }) => privileged).length} may need your password`
    }

    const failed = count('failed')
    const attention = count('attention')
    const skipped = count('skipped')

    return (
      clauses(
        failed > 0 && `${failed} failed`,
        attention > 0 && plural(attention, 'needs attention', 'need attention'),
        skipped > 0 && `${skipped} skipped`
      ) || `${plural(optimizer.outcomes.length, 'task', 'tasks')} done`
    )
  })

  const action = $derived.by(() => {
    if (optimizer.running) {
      return 'Optimizing'
    }

    return optimizer.outcomes.length > 0 ? 'Optimize again' : 'Optimize'
  })
</script>

<Page title={headline}>
  {#snippet subtitle()}
    <p class="truncate text-foreground-secondary">{summary}</p>
  {/snippet}

  {#snippet actions()}
    <Button
      variant={optimizer.outcomes.length > 0 ? 'secondary' : 'default'}
      size="lg"
      disabled={optimizer.running}
      onclick={() => optimizer.optimize(TASKS.map(({ optimization }) => optimization))}
    >
      <SteadyLabel labels={['Optimize', 'Optimizing', 'Optimize again']} current={action} />
    </Button>
  {/snippet}

  {#if optimizer.machine}
    {@const { memory, disk, bootedAt } = optimizer.machine}
    <MetaList>
      <dt>Memory</dt>
      <dd class="truncate">
        {gibibytes.format(memory.used / 2 ** 30)} of {gibibytes.format(memory.total / 2 ** 30)} GB in
        use
      </dd>
      <dt>Disk</dt>
      <dd class="truncate">
        {gigabytes.format((disk.total - disk.used) / 1e9)} GB free of {gigabytes.format(
          disk.total / 1e9
        )} GB
      </dd>
      <dt>Uptime</dt>
      <dd class="truncate">{duration(Date.now() - Date.parse(bootedAt))}</dd>
    </MetaList>
  {/if}

  {#each GROUPS as [group, tasks] (group)}
    <ListCard title={group}>
      {#each tasks as task (task.optimization)}
        {@render row(task)}
      {/each}
    </ListCard>
  {/each}
</Page>

{#snippet row({ optimization, privileged }: Task)}
  {@const { name, description } = CATALOG[optimization]}
  {@const outcome = optimizer.outcomeOf(optimization)}
  <Item role="listitem">
    <ItemContent>
      <ItemTitle>
        <span class="truncate">{name}</span>
        {#if privileged}
          <LockIcon class="size-3.5 shrink-0 icon-tertiary" aria-label="Needs an administrator" />
        {/if}
      </ItemTitle>
      <ItemDescription>
        {#if outcome}
          <span class={TONES[outcome.status]}>{outcome.message}</span>
        {:else}
          {description}
        {/if}
      </ItemDescription>
    </ItemContent>
    <ItemActions>
      {#if outcome?.review}
        {@const { review } = outcome}
        <Button variant="secondary" onclick={() => OptimizeService.review(review)}>Review</Button>
      {/if}
      <Button
        variant="secondary"
        disabled={optimizer.running}
        onclick={() => optimizer.optimize([optimization])}
      >
        <SteadyLabel
          labels={['Run', 'Running']}
          current={optimizer.isRunning(optimization) ? 'Running' : 'Run'}
        />
      </Button>
    </ItemActions>
  </Item>
{/snippet}
