<script lang="ts">
  import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw'
  import { Button } from '$primitives/ui/button'
  import type { Sources } from './sources.svelte'

  let { sources }: { sources: Sources } = $props()
</script>

<span class="sr-only" role="status">
  {#if sources.checking}
    Checking
  {:else if sources.upgrading}
    Upgrading
  {/if}
</span>
{#if !sources.loading && sources.ready > 0}
  {#if !sources.busy}
    <Button variant="ghost" size="icon" aria-label="Check" onclick={() => sources.refresh()}>
      <RefreshCwIcon />
    </Button>
  {/if}
  <Button size="lg" onclick={() => sources.upgradeReady()}>Upgrade all</Button>
{:else if !sources.busy}
  <Button
    variant={sources.checked ? 'secondary' : 'default'}
    size="lg"
    onclick={() => sources.refresh()}
  >
    Check
  </Button>
{/if}
