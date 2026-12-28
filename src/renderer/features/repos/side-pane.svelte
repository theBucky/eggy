<script lang="ts" module>
  // The window has one plan at a time, also while one repository's page replaces another's.
  let moving = Promise.resolve()

  function queue(move: () => Promise<void>): void {
    moving = moving.then(move)
  }
</script>

<script lang="ts" generics="Item">
  import { untrack } from 'svelte'
  import type { Snippet } from 'svelte'
  import { ShellService } from '$client/mygo'

  const PANE_WIDTH = 640
  const COLUMN_SHARE = 240
  const COLUMN_MIN_WIDTH = 384
  const DURATION = 200

  let {
    item,
    children,
    pane
  }: {
    item: Item | undefined
    children: Snippet
    pane: Snippet<[Item, boolean]>
  } = $props()

  let layout: HTMLElement
  let wrapper = $state<HTMLElement>()

  let shown = $state.raw<Item>()
  let sliding = $state.raw<{ width: string; content: number }>()

  let destroyed = false

  const revealed = $derived(item !== undefined && sliding === undefined)

  $effect(() => {
    const next = item

    untrack(() => {
      const open = next !== undefined
      const opened = shown !== undefined

      if (open) {
        shown = next
      }

      if (sliding === undefined && open !== opened) {
        slide(open)
      }
    })
  })

  $effect(() => () => {
    destroyed = true
    queue(async () => {
      if ((await ShellService.planCollapse()) !== 0) {
        await animate(ShellService.move)
      }
    })
  })

  function slide(open: boolean): void {
    const from = open || !wrapper ? 0 : wrapper.getBoundingClientRect().width

    sliding = { width: `${from}px`, content: open ? PANE_WIDTH : from }
    queue(() => resize(open, from))
  }

  async function resize(open: boolean, from: number): Promise<void> {
    if (destroyed) {
      return
    }

    const grown = open
      ? await ShellService.planExpansion(PANE_WIDTH - COLUMN_SHARE)
      : await ShellService.planCollapse()

    if (destroyed) {
      return
    }

    const to = open ? Math.min(PANE_WIDTH, layout.clientWidth + grown - COLUMN_MIN_WIDTH) : 0
    const content = Math.max(from, to)

    if (grown === 0) {
      await animate((share) => {
        sliding = { width: `${from + (to - from) * share}px`, content }
      })
    } else {
      const rate = (to - from) / grown

      sliding = { width: `calc(${from}px + (100vw - ${window.innerWidth}px) * ${rate})`, content }
      await animate(ShellService.move)
    }

    if (destroyed) {
      return
    }

    if ((item !== undefined) !== open) {
      slide(item !== undefined)

      return
    }

    sliding = undefined

    if (!open) {
      shown = undefined
    }
  }

  // WebKit paints a resize one frame late. One step per frame keeps that lag steady, where a timer
  // of its own pace makes the pane's edge flicker.
  async function animate(step: (share: number) => Promise<void> | void): Promise<void> {
    const start = performance.now()

    for (let time = 0; time < 1;) {
      time = Math.min((performance.now() - start) / DURATION, 1)
      await step(time * time * (3 - 2 * time))
      await new Promise(requestAnimationFrame)
    }
  }
</script>

<div bind:this={layout} class="absolute inset-0 flex">
  <div class="relative flex-1" style:min-width="{COLUMN_MIN_WIDTH}px">
    {@render children()}
  </div>

  {#if shown !== undefined}
    <div
      bind:this={wrapper}
      class={['relative min-w-0', sliding && 'flex-none overflow-hidden border-l']}
      style:width={sliding?.width ?? `${PANE_WIDTH}px`}
    >
      <div
        class={[sliding ? 'absolute inset-y-0 right-0' : 'size-full', 'border-l']}
        style:width={sliding ? `${sliding.content}px` : undefined}
      >
        {@render pane(shown, revealed)}
      </div>
    </div>
  {/if}
</div>
