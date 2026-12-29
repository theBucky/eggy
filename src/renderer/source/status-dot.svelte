<script lang="ts">
  import { Spinner } from '$primitives/ui/spinner'
  import type { Status } from './status'

  const dots = {
    unknown: 'bg-foreground/28',
    checking: undefined,
    'check-failed': 'bg-icon-danger',
    current: 'bg-icon-success',
    outdated: 'bg-icon-accent',
    diverged: 'bg-icon-accent',
    queued: undefined,
    upgrading: undefined,
    'upgrade-failed': 'bg-icon-danger',
    upgraded: 'bg-icon-success'
  } satisfies Record<Status, string | undefined>

  let { status }: { status: Status } = $props()

  const dot = $derived(dots[status])
</script>

<span class="flex size-5 shrink-0 items-center justify-center">
  {#if dot}
    <span class={['size-1.5 rounded-full [corner-shape:round]', dot]}></span>
  {:else}
    <Spinner />
  {/if}
</span>
