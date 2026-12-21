<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Item, ItemContent, ItemDescription } from './ui/item'

  let { children }: { children: Snippet } = $props()
</script>

<Item size="xs" role="listitem">
  <ItemContent>
    <ItemDescription>
      {@render children()}
    </ItemDescription>
  </ItemContent>
</Item>
