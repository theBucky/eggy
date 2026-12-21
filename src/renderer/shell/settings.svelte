<script lang="ts">
  import type { Repos } from '$features/repos/repos.svelte'
  import RootField from '$features/repos/root-field.svelte'
  import Page from '$primitives/page.svelte'
  import {
    Field,
    FieldContent,
    FieldDescription,
    FieldGroup,
    FieldLabel,
    FieldSeparator
  } from '$primitives/ui/field'
  import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue
  } from '$primitives/ui/select'
  import { Switch } from '$primitives/ui/switch'
  import { THEMES } from '$shared/shell'
  import type { Theme } from '$shared/shell'
  import type { Preferences } from './preferences.svelte'

  const LABELS: Record<Theme, string> = { system: 'System', light: 'Light', dark: 'Dark' }
  const items = THEMES.map((value) => ({ value, label: LABELS[value] }))

  let { repos, preferences }: { repos: Repos; preferences: Preferences } = $props()
</script>

<Page title="Settings">
  <section class="mt-8">
    <FieldGroup>
      <RootField {repos} />
      <FieldSeparator />
      <Field orientation="horizontal">
        <FieldContent>
          <FieldLabel for="check-on-launch">Check for upgrades on launch</FieldLabel>
          <FieldDescription>
            Check every application and package and fetch every repository as soon as the app opens.
          </FieldDescription>
        </FieldContent>
        <Switch id="check-on-launch" bind:checked={preferences.checkOnLaunch} />
      </Field>
      <FieldSeparator />
      <Field orientation="horizontal">
        <FieldContent>
          <FieldLabel for="theme">Theme</FieldLabel>
          <FieldDescription>Follow the system appearance, or stay light or dark.</FieldDescription>
        </FieldContent>
        <Select
          type="single"
          {items}
          bind:value={() => preferences.theme, (value) => (preferences.theme = value as Theme)}
        >
          <SelectTrigger id="theme">
            <SelectValue />
          </SelectTrigger>
          <SelectContent align="end">
            {#each items as { value, label } (value)}
              <SelectItem {value} {label} />
            {/each}
          </SelectContent>
        </Select>
      </Field>
    </FieldGroup>
  </section>
</Page>
