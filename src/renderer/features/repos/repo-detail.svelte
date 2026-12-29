<script lang="ts">
  import ChevronDownIcon from '@lucide/svelte/icons/chevron-down'
  import ChevronUpIcon from '@lucide/svelte/icons/chevron-up'
  import type { Commit } from '$client/mygo'
  import { nameOf, tilde } from '$client/paths'
  import FailureAlert from '$primitives/failure-alert.svelte'
  import { ago } from '$primitives/format'
  import ListCard from '$primitives/list-card.svelte'
  import MetaLink from '$primitives/meta-link.svelte'
  import MetaList from '$primitives/meta-list.svelte'
  import MetaText from '$primitives/meta-text.svelte'
  import Page from '$primitives/page.svelte'
  import { Badge } from '$primitives/ui/badge'
  import { Button } from '$primitives/ui/button'
  import { Item, ItemActions, ItemContent, ItemDescription, ItemTitle } from '$primitives/ui/item'
  import type { StatusBadge } from '$source/status'
  import CommitDiff from './commit-diff.svelte'
  import PullButton from './pull-button.svelte'
  import { behind, diverged, offsetsOf } from './repos.svelte'
  import type { Entry, Repos } from './repos.svelte'
  import SidePane from './side-pane.svelte'

  let { repos, entry }: { repos: Repos; entry: Entry } = $props()

  const { repo, task } = $derived(entry)
  const { remote, sync, history } = $derived(repo.tracking)
  const { unpushed, pushed } = $derived(history)

  let showUnpushed = $state(false)
  let selected = $state<Commit>()

  const listedUnpushed = $derived(showUnpushed || pushed.length === 0 ? unpushed : [])
  const opened = $derived(
    [...listedUnpushed, ...pushed].some(({ hash }) => hash === selected?.hash)
      ? selected
      : undefined
  )

  const aheadLabel = $derived(
    `${unpushed.length}${(sync?.ahead ?? 0) > unpushed.length ? '+' : ''} ahead`
  )

  const badge = $derived.by((): StatusBadge => {
    if (task?.command === 'fetch' && task.status === 'running') {
      return { label: 'Checking', variant: 'secondary' }
    }

    if (sync === null) {
      return { label: 'Gone', variant: 'destructive' }
    }

    const { ahead, behind } = sync

    if (ahead === 0 && behind === 0) {
      return { label: 'Up to date', variant: 'success' }
    }

    return { label: offsetsOf(sync), variant: behind > 0 ? 'info' : 'secondary' }
  })
</script>

<SidePane item={opened}>
  <Page title={nameOf(repo.path)}>
    {#snippet subtitle()}
      <span class="select-text">{tilde(repo.path)}</span>
    {/snippet}

    {#snippet actions()}
      {#if diverged(entry)}
        <PullButton {repos} {entry} command="rebase" variant="destructive-soft" size="lg" />
      {/if}
      <PullButton
        {repos}
        {entry}
        command="pull"
        variant={behind(entry) ? 'default' : 'secondary'}
        size="lg"
      />
    {/snippet}

    <MetaList>
      <MetaText term="Branch" value={repo.branch} />
      <MetaText term="Upstream" value={repo.upstream}>
        <Badge variant={badge.variant}>{badge.label}</Badge>
      </MetaText>
      {#if remote.page === undefined}
        <MetaText term="Remote" value={remote.url} />
      {:else}
        <MetaLink term="Remote" href={remote.page}>{remote.url}</MetaLink>
      {/if}
    </MetaList>

    {#if task?.status === 'failed'}
      <FailureAlert
        title={task.command === 'fetch' ? 'Fetch failed' : 'Pull failed'}
        message={task.message}
      />
    {/if}

    {#if unpushed.length > 0 || pushed.length > 0}
      <ListCard
        title="Recent commits"
        actions={unpushed.length > 0 && pushed.length > 0 ? ahead : undefined}
      >
        {#each listedUnpushed as commit (commit.hash)}
          {@render row(commit, false)}
        {/each}
        {#each pushed as commit (commit.hash)}
          {@render row(commit, true)}
        {/each}
      </ListCard>
    {/if}
  </Page>

  {#snippet pane(commit, revealed)}
    <CommitDiff path={repo.path} {commit} {revealed} onclose={() => (selected = undefined)} />
  {/snippet}
</SidePane>

{#snippet ahead()}
  <Button
    variant="ghost"
    aria-expanded={showUnpushed}
    onclick={() => (showUnpushed = !showUnpushed)}
  >
    {aheadLabel}
    {#if showUnpushed}
      <ChevronUpIcon />
    {:else}
      <ChevronDownIcon />
    {/if}
  </Button>
{/snippet}

{#snippet row(commit: Commit, published: boolean)}
  {@const active = commit.hash === selected?.hash}
  <div role="listitem">
    <Item>
      {#snippet child({ props })}
        <button
          {...props}
          type="button"
          aria-pressed={active}
          onclick={() => (selected = active ? undefined : commit)}
        >
          <ItemContent>
            <ItemTitle>
              <span class={['truncate-fade', !published && !active && 'text-muted-foreground']}>
                {commit.subject}
              </span>
            </ItemTitle>
            <ItemDescription>{commit.author}, {ago(commit.date)}</ItemDescription>
          </ItemContent>
          <ItemActions>
            <span class="font-mono text-sm text-muted-foreground">{commit.hash}</span>
          </ItemActions>
        </button>
      {/snippet}
    </Item>
  </div>
{/snippet}
