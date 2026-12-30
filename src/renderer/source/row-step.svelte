<script lang="ts">
  import CheckIcon from '@lucide/svelte/icons/check'
  import { Button } from '$primitives/ui/button'
  import { ItemActions } from '$primitives/ui/item'
  import { Spinner } from '$primitives/ui/spinner'
  import type { Step } from './status'

  const tones = {
    queued: 'text-muted-foreground',
    running: 'text-foreground-secondary',
    done: 'text-success'
  } satisfies Record<Exclude<Step['status'], 'action'>, string>

  let { step, locked }: { step: Step | undefined; locked: boolean } = $props()
</script>

{#if step?.status === 'action'}
  {#if !locked}
    <ItemActions>
      <div class="relative z-2 grid min-w-22">
        <Button variant="secondary" onclick={step.run}>{step.label}</Button>
      </div>
    </ItemActions>
  {/if}
{:else if step}
  <ItemActions>
    <span class={['flex items-center gap-1.5 whitespace-nowrap tabular-nums', tones[step.status]]}>
      {#if step.status === 'running'}
        <Spinner />
      {:else if step.status === 'done'}
        <CheckIcon class="size-3.5 shrink-0" />
      {/if}
      {step.label}
    </span>
  </ItemActions>
{/if}
