<script lang="ts">
  import type { Theme } from '$client/mygo'
  import type { Repos } from '$features/repos/repos.svelte'
  import RootField from '$features/repos/root-field.svelte'
  import Page from '$primitives/page.svelte'
  import { Card } from '$primitives/ui/card'
  import {
    Field,
    FieldContent,
    FieldDescription,
    FieldGroup,
    FieldLabel
  } from '$primitives/ui/field'
  import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue
  } from '$primitives/ui/select'
  import { Switch } from '$primitives/ui/switch'
  import type { Preferences } from './preferences.svelte'

  const items: Array<{ value: Theme; label: string }> = [
    { value: 'system', label: 'System' },
    { value: 'light', label: 'Light' },
    { value: 'dark', label: 'Dark' }
  ]

  let { repos, preferences }: { repos: Repos; preferences: Preferences } = $props()

  function chooseTheme(chosen: string): void {
    const item = items.find(({ value }) => value === chosen)

    if (item !== undefined) {
      preferences.theme = item.value
    }
  }
</script>

<Page title="Settings">
  <div class="shrink-0">
    <Card>
      <FieldGroup>
        <RootField {repos} />
        <Field>
          <FieldContent>
            <FieldLabel for="check-on-launch">Check for upgrades on launch</FieldLabel>
            <FieldDescription>
              Check every application and package and fetch every repository as soon as the app
              opens.
            </FieldDescription>
          </FieldContent>
          <Switch id="check-on-launch" bind:checked={preferences.checkOnLaunch} />
        </Field>
        <Field>
          <FieldContent>
            <FieldLabel for="theme">Theme</FieldLabel>
            <FieldDescription>Follow the system appearance, or stay light or dark.</FieldDescription
            >
          </FieldContent>
          <Select type="single" {items} value={preferences.theme} onValueChange={chooseTheme}>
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
    </Card>
  </div>
</Page>
