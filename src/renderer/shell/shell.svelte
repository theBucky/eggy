<script lang="ts">
  import IconGauge from '@tabler/icons-svelte/icons/gauge'
  import IconHome from '@tabler/icons-svelte/icons/home'
  import IconSettings from '@tabler/icons-svelte/icons/settings'
  import type { Snippet } from 'svelte'
  import { events } from '$client/mygo'
  import AppDetail from '$features/apps/app-detail.svelte'
  import AppGroup from '$features/apps/app-group.svelte'
  import QuitDialog from '$features/apps/quit-dialog.svelte'
  import Optimize from '$features/optimize/optimize.svelte'
  import { Optimizer } from '$features/optimize/optimizer.svelte'
  import PackageDetail from '$features/packages/package-detail.svelte'
  import PackageGroup from '$features/packages/package-group.svelte'
  import RepoDetail from '$features/repos/repo-detail.svelte'
  import RepoGroup from '$features/repos/repo-group.svelte'
  import {
    Sidebar,
    SidebarContent,
    SidebarInset,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarProvider
  } from '$primitives/ui/sidebar'
  import { Spinner } from '$primitives/ui/spinner'
  import Home from './home.svelte'
  import { Preferences } from './preferences.svelte'
  import Settings from './settings.svelte'
  import { Sources } from './sources.svelte'
  import type { Detail, View } from './view'

  const sources = new Sources()
  const { apps, packages, repos } = sources
  const optimizer = new Optimizer()
  const preferences = new Preferences()

  let view = $state<View>({ page: 'home' })

  const app = $derived(view.page === 'app' ? apps.find(view.id) : undefined)
  const pkg = $derived(view.page === 'package' ? packages.find(view.id) : undefined)
  const repo = $derived(view.page === 'repo' ? repos.find(view.id) : undefined)
  const page = $derived('id' in view && !app && !pkg && !repo ? 'home' : view.page)

  if (preferences.checkOnLaunch) {
    sources.refresh()
  } else {
    sources.scan()
  }

  events.menuCommand.on((command) => {
    if (command === 'settings') {
      view = { page: 'settings' }
    } else if (!sources.busy) {
      sources.refresh()
    }
  })
</script>

<div class="fixed inset-x-0 top-0 h-10 [--app-region:drag]"></div>

<SidebarProvider style="--sidebar-width: 18rem">
  <Sidebar variant="inset">
    <div class="px-1 pt-12 pb-2">
      <SidebarMenu>
        {@render nav('home', IconHome, 'Home', outdated)}
        {@render nav('optimize', IconGauge, 'Optimize', optimizing)}
      </SidebarMenu>
    </div>

    <SidebarContent class="overflow-fade-y">
      <AppGroup {apps} selected={app?.id} onselect={(id) => (view = { page: 'app', id })} />
      {#if packages.installed}
        <PackageGroup
          {packages}
          selected={pkg?.id}
          onselect={(id) => (view = { page: 'package', id })}
        />
      {/if}
      <RepoGroup {repos} selected={repo?.id} onselect={(id) => (view = { page: 'repo', id })} />
    </SidebarContent>

    <div class="px-1 py-2">
      <SidebarMenu>
        {@render nav('settings', IconSettings, 'Settings')}
      </SidebarMenu>
    </div>
  </Sidebar>

  <SidebarInset>
    {#if page === 'settings'}
      <Settings {repos} {preferences} />
    {:else if page === 'optimize'}
      <Optimize {optimizer} />
    {:else if repo}
      {#key repo.id}
        <RepoDetail {repos} entry={repo} />
      {/key}
    {:else if app}
      {#key app.id}
        <AppDetail {apps} entry={app} />
      {/key}
    {:else if pkg}
      {#key pkg.id}
        <PackageDetail {packages} entry={pkg} />
      {/key}
    {:else}
      <Home {sources} onselect={(detail) => (view = detail)} />
    {/if}
  </SidebarInset>
</SidebarProvider>

<QuitDialog prompt={apps.prompt} />

{#snippet nav(
  target: Exclude<View['page'], Detail['page']>,
  Icon: typeof IconHome,
  label: string,
  trailing?: Snippet
)}
  <SidebarMenuItem>
    <SidebarMenuButton isActive={page === target} onclick={() => (view = { page: target })}>
      <Icon />
      <span class="flex-1 truncate-fade">{label}</span>
      {@render trailing?.()}
    </SidebarMenuButton>
  </SidebarMenuItem>
{/snippet}

{#snippet outdated()}
  {#if sources.outdated > 0}
    <span class="font-mono text-xs text-info">{sources.outdated}</span>
  {/if}
{/snippet}

{#snippet optimizing()}
  {#if optimizer.running}
    <Spinner />
  {/if}
{/snippet}
