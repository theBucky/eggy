<script lang="ts">
  import type { Snippet } from 'svelte'

  let { class: className, children }: { class?: string; children?: Snippet } = $props()
</script>

<!-- WebKit runs no transition on an anchored pseudo-element, so the highlight is an element. -->
<div data-fluid-hover class={className}>
  <div data-fluid-hover-highlight></div>
  {@render children?.()}
</div>
