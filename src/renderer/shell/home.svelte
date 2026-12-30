<script lang="ts">
  import AppCard from '$features/apps/app-card.svelte'
  import PackageCard from '$features/packages/package-card.svelte'
  import RepoCard from '$features/repos/repo-card.svelte'
  import { plural } from '$primitives/english'
  import { clauses } from '$primitives/format'
  import Page from '$primitives/page.svelte'
  import HomeActions from './home-actions.svelte'
  import type { Sources } from './sources.svelte'
  import type { Detail } from './view'

  let { sources, onselect }: { sources: Sources; onselect: (detail: Detail) => void } = $props()

  const { apps, packages, repos } = $derived(sources)

  const diverged = $derived(sources.count('diverged'))
  const attention = $derived(sources.failed + diverged)

  const headline = $derived.by(() => {
    if (sources.scanning) {
      return 'Scanning'
    }

    if (sources.checking) {
      return 'Checking for upgrades'
    }

    if (sources.upgrading) {
      return 'Upgrading'
    }

    if (sources.ready > 0) {
      return `${plural(sources.outdated, 'upgrade', 'upgrades')} waiting`
    }

    if (attention > 0) {
      return `${plural(attention, 'item needs', 'items need')} attention`
    }

    return sources.checked ? 'Everything is up to date' : 'Not checked yet'
  })

  const summary = $derived.by(() => {
    if (sources.scanning) {
      return 'Apps, packages, and repositories'
    }

    if (sources.checking) {
      const known = sources.total - sources.count('unknown')

      return `${known - sources.count('checking')} of ${known} checked`
    }

    if (sources.upgrading) {
      const done = sources.count('upgraded')
      const failed = sources.count('upgrade-failed')
      const total = done + failed + sources.count('queued', 'upgrading')

      return clauses(`${done} of ${total} done`, failed > 0 && `${failed} failed`)
    }

    if (attention > 0) {
      return clauses(
        sources.ready > 0 && `${sources.ready} ready`,
        sources.failed > 0 && `${sources.failed} failed`,
        diverged > 0 && plural(diverged, 'needs a rebase', 'need a rebase')
      )
    }

    const behind = sources.ready > 0
    const counts = [
      { count: (behind ? apps.outdated : apps.entries).length, one: 'app', many: 'apps' },
      {
        count: (behind ? packages.outdated : packages.requested).length,
        one: 'package',
        many: 'packages'
      },
      {
        count: (behind ? repos.outdated : repos.entries).length,
        one: 'repository',
        many: 'repositories'
      }
    ]

    return clauses(...counts.map(({ count, one, many }) => count > 0 && plural(count, one, many)))
  })
</script>

<Page title={headline}>
  {#snippet subtitle()}{summary}{/snippet}

  {#snippet actions()}
    <HomeActions {sources} />
  {/snippet}

  <AppCard {apps} locked={sources.refreshing} onselect={(id) => onselect({ page: 'app', id })} />
  {#if packages.installed}
    <PackageCard
      {packages}
      locked={sources.refreshing}
      onselect={(id) => onselect({ page: 'package', id })}
    />
  {/if}
  <RepoCard {repos} locked={sources.refreshing} onselect={(id) => onselect({ page: 'repo', id })} />
</Page>
