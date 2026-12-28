<script lang="ts" module>
  import type { Status } from './status'

  const dots = {
    unknown: 'bg-foreground/28',
    failed: 'bg-icon-danger',
    outdated: 'bg-icon-accent',
    current: 'bg-icon-success'
  } satisfies Record<Exclude<Status, 'running'>, string>
</script>

<script lang="ts">
  import { Spinner } from '$primitives/ui/spinner'

  let { status }: { status: Status } = $props()
</script>

<span class="flex size-5 shrink-0 items-center justify-center">
  {#if status === 'running'}
    <Spinner />
  {:else}
    <span class={['size-1.5 rounded-full [corner-shape:round]', dots[status]]}></span>
  {/if}
</span>
