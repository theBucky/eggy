<script lang="ts">
  import { onMount } from 'svelte'
  import IconLock from '@tabler/icons-svelte/icons/lock'
  import { OptimizeService } from '$client/mygo'
  import type { Task, Update } from '$client/mygo'
  import { list, plural } from '$primitives/english'
  import { duration } from '$primitives/format'
  import ListCard from '$primitives/list-card.svelte'
  import MetaList from '$primitives/meta-list.svelte'
  import Page from '$primitives/page.svelte'
  import { Button } from '$primitives/ui/button'
  import {
    Item,
    ItemActions,
    ItemContent,
    ItemDescription,
    ItemSeparator,
    ItemTitle
  } from '$primitives/ui/item'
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
      return `${optimizer.done} of ${optimizer.batch.length} done.`
    }

    const counts = (
      ['unchanged', 'skipped', 'unavailable', 'failed', 'attention'] as const
    ).flatMap((status) => {
      const n = count(status)

      if (n === 0) {
        return []
      }

      return [
        status === 'attention' ? plural(n, 'needs attention', 'need attention') : `${n} ${status}`
      ]
    })

    if (counts.length > 0) {
      return `${list.format(counts)}.`
    }

    return `${TASKS.length} tasks refresh caches, compact databases, and repair settings. ${TASKS.filter(({ privileged }) => privileged).length} may ask for your password.`
  })
</script>

<Page title={headline}>
  {#snippet subtitle()}
    <p class="truncate text-muted-foreground">{summary}</p>
  {/snippet}

  {#snippet actions()}
    <Button
      variant={optimizer.outcomes.length > 0 ? 'secondary' : 'primary'}
      disabled={optimizer.running}
      onclick={() => optimizer.optimize(TASKS.map(({ optimization }) => optimization))}
    >
      {#if optimizer.running}
        Optimizing
      {:else if optimizer.outcomes.length > 0}
        Optimize again
      {:else}
        Optimize
      {/if}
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
      {#each tasks as task, index (task.optimization)}
        {#if index > 0}<ItemSeparator decorative />{/if}
        {@render row(task)}
      {/each}
    </ListCard>
  {/each}
</Page>

{#snippet row({ optimization, privileged }: Task)}
  {@const { name, description } = CATALOG[optimization]}
  {@const outcome = optimizer.outcomeOf(optimization)}
  <Item size="xs" role="listitem">
    <ItemContent>
      <ItemTitle>
        <span class="line-clamp-1">{name}</span>
        {#if privileged}
          <IconLock
            class="size-3.5 shrink-0 text-muted-foreground"
            aria-label="Needs an administrator"
          />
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
      <Button disabled={optimizer.running} onclick={() => optimizer.optimize([optimization])}>
        {optimizer.isRunning(optimization) ? 'Running' : 'Run'}
      </Button>
      {#if outcome?.review}
        {@const { review } = outcome}
        <Button onclick={() => OptimizeService.review(review)}>Review</Button>
      {/if}
    </ItemActions>
  </Item>
{/snippet}
