<script lang="ts">
  import type { Snippet } from 'svelte'

  let { term, href, children }: { term: string; href: string; children: Snippet } = $props()
</script>

<dt>{term}</dt>
<dd class="flex min-w-0">
  <a
    {href}
    target="_blank"
    class="min-w-0 rounded-xs text-info underline-offset-2 outline-none hover:underline focus-visible:outline-1 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid"
  >
    <span class="block truncate-fade">{@render children()}</span>
  </a>
</dd>
