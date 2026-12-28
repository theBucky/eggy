<script lang="ts">
  import SteadyLabel from '$primitives/steady-label.svelte'
  import { Button } from '$primitives/ui/button'
  import type { Sources } from './sources.svelte'

  let { sources }: { sources: Sources } = $props()

  const upgrading = $derived(!sources.checking && sources.bulk === 'running')
</script>

<span class="sr-only" role="status">
  {#if sources.checking}
    Checking
  {:else if upgrading}
    Upgrading
  {/if}
</span>
<Button variant="secondary" size="lg" disabled={sources.busy} onclick={() => sources.refresh()}>
  <SteadyLabel labels={['Check', 'Checking']} current={sources.checking ? 'Checking' : 'Check'} />
</Button>
<Button size="lg" disabled={sources.bulk !== 'ready'} onclick={() => sources.upgradeOutdated()}>
  <SteadyLabel
    labels={['Upgrade everything', 'Upgrading']}
    current={upgrading ? 'Upgrading' : 'Upgrade everything'}
  />
</Button>
