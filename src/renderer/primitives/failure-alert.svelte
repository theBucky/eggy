<script lang="ts">
  import IconAlertCircle from '@tabler/icons-svelte/icons/alert-circle'
  import { Alert, AlertDescription, AlertTitle } from './ui/alert'

  let { title, message }: { title: string; message: string } = $props()
</script>

<div class="mt-8">
  <Alert variant="destructive">
    <IconAlertCircle />
    <AlertTitle>{title}</AlertTitle>
    <AlertDescription>
      <p class="wrap-anywhere whitespace-pre-wrap select-text">{message}</p>
    </AlertDescription>
  </Alert>
</div>
