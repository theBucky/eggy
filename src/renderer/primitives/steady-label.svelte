<script lang="ts">
  let { labels, current }: { labels: Array<string>; current: string } = $props()
</script>

<!-- Every label takes the same cell, so its button keeps the width of the longest one. -->
<span class="grid text-center *:col-start-1 *:row-start-1">
  {#each labels as label (label)}
    <span class={[label !== current && 'invisible']}>{label}</span>
  {/each}
</span>
