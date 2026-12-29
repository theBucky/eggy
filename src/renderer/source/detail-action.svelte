<script lang="ts" generics="Entry extends { id: string }">
  import { Button } from '$primitives/ui/button'
  import type { Source } from './source.svelte'

  let { source, entry }: { source: Source<Entry>; entry: Entry } = $props()

  const step = $derived(source.stepOf(entry))
  const active = $derived(step?.status === 'done' ? undefined : step)
  const shown = $derived(active ?? source.idleAction(entry))
  const run = $derived(shown.status === 'action' ? shown.run : undefined)

  const variant = $derived.by(() => {
    if (active === undefined) {
      return 'secondary'
    }

    return source.statusOf(entry) === 'diverged' ? 'destructive-soft' : 'default'
  })
</script>

<div class="grid min-w-28 tabular-nums">
  <Button {variant} size="lg" disabled={run === undefined} onclick={run}>
    <span class={[shown.status !== 'action' && 'text-foreground-secondary']}>{shown.label}</span>
  </Button>
</div>
