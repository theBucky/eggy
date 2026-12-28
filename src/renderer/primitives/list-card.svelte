<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Card } from './ui/card'
  import { ItemGroup } from './ui/item'

  let { title, children }: { title: string; children: Snippet } = $props()
</script>

<section class="mt-8 flex shrink-0 flex-col gap-3">
  <h2 class="truncate px-2 text-sm text-foreground-secondary">{title}</h2>
  <Card>
    <div class="my-2">
      <ItemGroup>{@render children()}</ItemGroup>
    </div>
  </Card>
</section>
