<script lang="ts">
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";

  const TITLES: Record<number, string> = {
    403: "You don't have access to this",
    404: "Page not found"
  };
</script>

<svelte:head>
  <title>{TITLES[page.status] ?? "Something went wrong"} | Bondhu Care admin</title>
</svelte:head>

<Empty.Root>
  <Empty.Header>
    <Empty.Title>{TITLES[page.status] ?? "Something went wrong"}</Empty.Title>
    <Empty.Description>
      {page.error?.message}
      {#if page.error?.errorId}
        <br />Reference: <code>{page.error.errorId}</code>
      {/if}
    </Empty.Description>
  </Empty.Header>
  <Empty.Content>
    <Button href={resolve("admin")}>Go to the dashboard</Button>
  </Empty.Content>
</Empty.Root>
