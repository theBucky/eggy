<script lang="ts" generics="Label extends string">
  let { labels, current }: { labels: Array<Label>; current: NoInfer<Label> } = $props()
</script>

<span class="grid text-center *:col-start-1 *:row-start-1">
  {#each labels as label (label)}
    <span class={[label !== current && 'invisible']}>{label}</span>
  {/each}
</span>
