<script lang="ts">
  import { ItemTitle } from '$primitives/ui/item'

  let { name, onselect }: { name: string; onselect: () => void } = $props()
</script>

<ItemTitle>
  <button type="button" class="stretched min-w-0" onclick={onselect}>
    <span class="block truncate-fade">{name}</span>
  </button>
</ItemTitle>
