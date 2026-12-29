<script lang="ts">
  import type { ComponentProps } from 'svelte'
  import Section from './section.svelte'
  import { ItemGroup } from './ui/item'

  let { children, ...section }: ComponentProps<typeof Section> = $props()
</script>

<Section {...section}>
  <ItemGroup>{@render children()}</ItemGroup>
</Section>
