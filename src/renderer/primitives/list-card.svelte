<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Card, CardContent } from './ui/card'
  import { ItemGroup } from './ui/item'

  let { title, children }: { title: string; children: Snippet } = $props()
</script>

<section class="mt-8 flex flex-col gap-2">
  <h2 class="truncate text-xs text-muted-foreground">{title}</h2>
  <Card>
    <CardContent>
      <ItemGroup>{@render children()}</ItemGroup>
    </CardContent>
  </Card>
</section>
