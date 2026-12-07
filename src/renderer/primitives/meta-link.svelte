<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Button } from './ui/button'

  let { href, children }: { href: string; children: Snippet } = $props()
</script>

<dd class="-ml-2 flex min-w-0 font-mono">
  <Button variant="link" size="sm" {href} target="_blank" class="min-w-0 shrink">
    <span class="truncate-fade">{@render children()}</span>
  </Button>
</dd>
