<script lang="ts">
  import type { Snippet } from 'svelte'

  let { term, value, children }: { term: string; value: string; children?: Snippet } = $props()
</script>

<dt>{term}</dt>
<dd class="flex min-w-0 items-center gap-2">
  <span class="truncate-fade select-text">{value}</span>
  {@render children?.()}
</dd>
