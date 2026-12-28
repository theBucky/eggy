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

  const headline = $derived.by(() => {
    if (sources.scanning) {
      return 'Scanning'
    }

    if (sources.checking) {
      return 'Checking for upgrades'
    }

    if (sources.outdated > 0) {
      return `${plural(sources.outdated, 'upgrade', 'upgrades')} waiting`
    }

    if (sources.checkFailed) {
      return 'Some checks failed'
    }

    return sources.checked ? 'Everything is up to date' : 'Nothing checked yet'
  })

  const summary = $derived.by(() => {
    if (sources.scanning) {
      return 'Apps, packages, and repositories'
    }

    const behind = sources.outdated > 0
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
  {#snippet subtitle()}
    <p class="truncate text-foreground-secondary">{summary}</p>
  {/snippet}

  {#snippet actions()}
    <HomeActions {sources} />
  {/snippet}

  <AppCard {apps} onselect={(id) => onselect({ page: 'app', id })} />
  {#if packages.installed}
    <PackageCard {packages} />
  {/if}
  <RepoCard {repos} onselect={(id) => onselect({ page: 'repo', id })} />
</Page>
