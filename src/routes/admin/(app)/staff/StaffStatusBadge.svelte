<script lang="ts">
  import { Badge } from "#lib/components/ui/badge/index.ts";

  type Props = { banned: boolean | null; hasPassword: boolean };

  let { banned, hasPassword }: Props = $props();
</script>

{#if banned}
  <Badge variant="destructive">Deactivated</Badge>
{:else if !hasPassword}
  <Badge variant="outline">Invited</Badge>
{:else}
  <Badge variant="secondary">Active</Badge>
{/if}
