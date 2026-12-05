<script lang="ts">
  import * as Alert from "#lib/components/ui/alert/index.ts";

  /** Errors that belong to the whole form rather than one field. */
  let { errors }: { errors: string[] | undefined } = $props();
</script>

{#if errors?.length}
  <Alert.Root variant="destructive">
    <Alert.Description>{errors.join(" ")}</Alert.Description>
  </Alert.Root>
{/if}
