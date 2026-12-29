<script lang="ts">
  import ListNote from '$primitives/list-note.svelte'
  import type { Source } from './source.svelte'

  let { source, empty }: { source: Source; empty: string } = $props()
</script>

<ListNote>
  {#if source.scanning}
    Scanning.
  {:else if source.checking}
    Checking.
  {:else if source.entries.length === 0}
    {empty}
  {:else}
    {source.checked ? 'Up to date.' : 'Not checked.'}
  {/if}
</ListNote>
