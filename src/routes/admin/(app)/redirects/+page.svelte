<script lang="ts">
  import { resolve } from "$app/paths";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import SignpostIcon from "@lucide/svelte/icons/signpost";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import { Badge } from "#lib/components/ui/badge/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as Table from "#lib/components/ui/table/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const PERMANENT = new Set([301, 308]);
  const filtered = $derived(Boolean(data.query.q));
</script>

<svelte:head>
  <title>Redirects | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">Redirects</h1>
    <p class="text-sm text-muted-foreground">
      Old addresses that send visitors on. Changing a published page's slug adds one by itself.
    </p>
  </div>
  <Button href={resolve("admin/redirects/new")}>
    <PlusIcon data-icon="inline-start" />
    Add a redirect
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Old or new address"
    aria-label="Search redirects"
    class="w-full sm:w-72"
  />
  <Button type="submit" variant="secondary">Search</Button>
  {#if filtered}
    <Button variant="ghost" href={resolve("admin/redirects")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.redirects.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <SignpostIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching redirects" : "No redirects yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear it."
          : "Add one when a page moves, e.g. from an older website."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Old address</Table.Head>
          <Table.Head>New address</Table.Head>
          <Table.Head>Type</Table.Head>
          <Table.Head class="text-right">Visits</Table.Head>
          <Table.Head>Last visit</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.redirects.items as item (item.id)}
          <Table.Row>
            <Table.Cell class="max-w-xs break-all whitespace-normal">
              <a
                href={resolve("/admin/(app)/redirects/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {item.fromPath}
              </a>
            </Table.Cell>
            <Table.Cell class="max-w-xs break-all whitespace-normal">{item.toPath}</Table.Cell>
            <Table.Cell>
              {#if PERMANENT.has(item.statusCode)}
                <Badge variant="secondary">Permanent</Badge>
              {:else}
                <Badge variant="outline">Temporary</Badge>
              {/if}
            </Table.Cell>
            <Table.Cell class="text-right tabular-nums">{item.hits}</Table.Cell>
            <Table.Cell class="text-muted-foreground">
              {item.lastHitAt ? formatDateTime(item.lastHitAt) : "Never"}
            </Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination
    total={data.redirects.total}
    page={data.redirects.page}
    pageSize={data.redirects.pageSize}
  />
{/if}
