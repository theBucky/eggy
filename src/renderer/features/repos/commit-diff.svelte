<script lang="ts">
  import { parsePatchFiles } from '@pierre/diffs'
  import type { CodeViewDiffItem } from '@pierre/diffs'
  import ExternalLinkIcon from '@lucide/svelte/icons/external-link'
  import FoldVerticalIcon from '@lucide/svelte/icons/fold-vertical'
  import UnfoldVerticalIcon from '@lucide/svelte/icons/unfold-vertical'
  import XIcon from '@lucide/svelte/icons/x'
  import { mount, unmount } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { failure } from '$client/failure'
  import type { Failure } from '$client/failure'
  import { RepoService } from '$client/mygo'
  import type { Commit, Patch } from '$client/mygo'
  import { plural } from '$primitives/english'
  import FailureAlert from '$primitives/failure-alert.svelte'
  import { ago } from '$primitives/format'
  import { verticalScrollbar } from '$primitives/scrollbar'
  import ToolbarButton from '$primitives/toolbar-button.svelte'
  import Toolbar from '$primitives/toolbar.svelte'
  import { changesOf, createViewer } from './diff-viewer'
  import FileHeader from './file-header.svelte'

  type Reply = ({ status: 'shown' } & Patch) | Failure

  type Detail = { commit: Commit; reply: Reply; items: Array<CodeViewDiffItem> }

  let {
    path,
    commit,
    revealed,
    onclose
  }: {
    path: string
    commit: Commit
    revealed: boolean
    onclose: () => void
  } = $props()

  let root: HTMLElement
  let summary: HTMLElement

  // Raw, since the viewer keys its render state on each diff's identity.
  let detail = $state.raw<Detail>()

  const expanded = new SvelteSet<string>()

  const headers = new Map<string, { host: HTMLElement; header: ReturnType<typeof mount> }>()

  const shown = $derived(detail?.commit ?? commit)
  const items = $derived(detail?.items ?? [])
  const visible = $derived(revealed && detail !== undefined)
  const allCollapsed = $derived(expanded.size === 0)

  const viewer = createViewer({
    renderCodeViewHeader: () => summary,
    renderCustomHeader: (_, { item }) => (item.type === 'diff' ? headerOf(item) : undefined)
  })

  function headerOf({ id, fileDiff }: CodeViewDiffItem): HTMLElement {
    const mounted = headers.get(id)

    if (mounted !== undefined) {
      return mounted.host
    }

    const host = document.createElement('div')

    const header = mount(FileHeader, {
      target: host,
      props: {
        fileDiff,
        get open() {
          return expanded.has(id)
        },
        ontoggle: (open) => toggle(id, host, open)
      }
    })

    headers.set(id, { host, header })

    return host
  }

  function toggle(id: string, host: HTMLElement, open: boolean): void {
    if (open) {
      expanded.add(id)

      return
    }

    const file = host.closest('diffs-container')

    if (file && file.getBoundingClientRect().top < root.getBoundingClientRect().top) {
      viewer.scrollTo({ type: 'item', id, offset: -1 })
    }

    expanded.delete(id)
  }

  function unmountHeaders(): void {
    for (const { header } of headers.values()) {
      void unmount(header)
    }

    headers.clear()
  }

  $effect(() => {
    viewer.setup(root)

    return () => {
      viewer.cleanUp()
      unmountHeaders()
    }
  })

  function itemsOf(hash: string, patch: string): Array<CodeViewDiffItem> {
    const files = parsePatchFiles(patch, { cacheKeyPrefix: `${path}:${hash}` }).flatMap(
      (parsed) => parsed.files
    )

    // A file whose type changes comes as a deletion and an addition under one name.
    return files.map((fileDiff, index) => ({ id: `${hash}:${index}`, type: 'diff', fileDiff }))
  }

  $effect(() => {
    const current = commit
    let live = true

    async function show(): Promise<void> {
      const reply = await RepoService.show(path, current.hash).then(
        (patch) => ({ status: 'shown' as const, ...patch }),
        failure
      )

      if (!live) {
        return
      }

      unmountHeaders()
      expanded.clear()
      detail = {
        commit: current,
        reply,
        items: reply.status === 'shown' ? itemsOf(current.hash, reply.diff) : []
      }
      viewer.scrollTo({ type: 'position', position: 0 })
    }

    void show()

    return () => {
      live = false
    }
  })

  $effect(() => {
    if (!visible) {
      return
    }

    viewer.setItems(
      items.map((item) => {
        const open = expanded.has(item.id)

        return { ...item, collapsed: !open, version: Number(open) }
      })
    )
  })

  function toggleAll(): void {
    if (allCollapsed) {
      for (const { id } of items) {
        expanded.add(id)
      }
    } else {
      expanded.clear()
    }
  }
</script>

<section class={['flex size-full flex-col transition-opacity', !visible && 'opacity-0']}>
  <header
    class="flex h-11 shrink-0 items-center justify-between gap-3 border-b pr-3 pl-5 [--app-region:drag]"
  >
    <div class="flex min-w-0 items-center gap-3">
      <span class="font-mono text-sm select-text">{shown.hash}</span>
      {#if detail?.reply.status === 'shown'}
        {@const { additions, deletions } = changesOf(
          items.flatMap(({ fileDiff }) => fileDiff.hunks)
        )}
        <span class="truncate text-sm text-muted-foreground"
          >{plural(items.length, 'file', 'files')}</span
        >
        <span class="flex gap-2 text-sm tabular-nums">
          <span class="text-success">+{additions}</span>
          <span class="text-destructive">-{deletions}</span>
        </span>
      {/if}
    </div>
    <div class="flex items-center gap-1">
      <Toolbar>
        {#if items.length > 0}
          <ToolbarButton
            label={allCollapsed ? 'Expand all files' : 'Collapse all files'}
            icon={allCollapsed ? UnfoldVerticalIcon : FoldVerticalIcon}
            onclick={toggleAll}
          />
        {/if}
        {#if detail?.commit.url}
          {@const url = detail.commit.url}
          <ToolbarButton
            label="Open in upstream"
            icon={ExternalLinkIcon}
            onclick={() => window.open(url)}
          />
        {/if}
        <ToolbarButton label="Close" icon={XIcon} onclick={onclose} />
      </Toolbar>
    </div>
  </header>

  <div
    bind:this={root}
    class="mb-2 flex-1 overflow-y-auto pr-scrollbar select-text"
    {@attach verticalScrollbar}
  >
    <div bind:this={summary} class="flex flex-col gap-2 py-4 pr-2 pl-5 wrap-anywhere">
      <h2 class="text-lg font-medium">{shown.subject}</h2>
      {#if detail?.reply.status === 'shown' && detail.reply.body}
        <p class="whitespace-pre-wrap text-foreground-secondary">{detail.reply.body}</p>
      {/if}
      <p class="flex gap-2 text-sm">
        <span class="text-foreground-secondary">{shown.author}</span>
        <span class="text-muted-foreground">committed {ago(shown.date)}</span>
      </p>
      {#if detail?.reply.status === 'failed'}
        <div class="mt-2">
          <FailureAlert title="Couldn't read the commit" message={detail.reply.message} />
        </div>
      {/if}
    </div>
  </div>
</section>
