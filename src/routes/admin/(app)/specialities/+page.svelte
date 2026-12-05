<script lang="ts">
  import { resolve } from "$app/paths";
  import LayersIcon from "@lucide/svelte/icons/layers";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import PublishStatusBadge from "#lib/components/PublishStatusBadge.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import * as Table from "#lib/components/ui/table/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import { publicPath } from "#lib/public-paths.ts";
  import { PUBLISH_STATUS_LABELS, type PublishStatus } from "#lib/publishing.ts";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const statuses = Object.entries(PUBLISH_STATUS_LABELS) as [PublishStatus, string][];
  const filtered = $derived(Boolean(data.query.q || data.query.status));

  function submitOnChange(event: Event & { currentTarget: HTMLSelectElement }) {
    event.currentTarget.form?.requestSubmit();
  }
</script>

<svelte:head>
  <title>Specialities | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">Specialities</h1>
    <p class="text-sm text-muted-foreground">
      Fields of medicine, such as cardiology. Every treatment belongs to one.
    </p>
  </div>
  <Button href={resolve("admin/specialities/new")}>
    <PlusIcon data-icon="inline-start" />
    Add a speciality
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Name"
    aria-label="Search specialities"
    class="w-full sm:w-72"
  />
  <NativeSelect.Root
    name="status"
    value={data.query.status ?? ""}
    onchange={submitOnChange}
    aria-label="Status"
  >
    <NativeSelect.Option value="">Any status</NativeSelect.Option>
    {#each statuses as [value, label] (value)}
      <NativeSelect.Option {value}>{label}</NativeSelect.Option>
    {/each}
  </NativeSelect.Root>
  <Button type="submit" variant="secondary">Search</Button>
  {#if filtered}
    <Button variant="ghost" href={resolve("admin/specialities")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.specialities.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <LayersIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching specialities" : "No specialities yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear the filters."
          : "Add the first one, then add its treatments."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Name</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head class="text-right">Treatments</Table.Head>
          <Table.Head class="text-right">Order</Table.Head>
          <Table.Head>Updated</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.specialities.items as item (item.id)}
          <Table.Row>
            <Table.Cell>
              <a
                href={resolve("/admin/(app)/specialities/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {item.name}
              </a>
              <div class="text-muted-foreground">{publicPath.speciality(item.slug)}</div>
            </Table.Cell>
            <Table.Cell><PublishStatusBadge status={item.status} /></Table.Cell>
            <Table.Cell class="text-right tabular-nums">{item.treatments}</Table.Cell>
            <Table.Cell class="text-right tabular-nums">{item.sortOrder}</Table.Cell>
            <Table.Cell class="text-muted-foreground">{formatDateTime(item.updatedAt)}</Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination
    total={data.specialities.total}
    page={data.specialities.page}
    pageSize={data.specialities.pageSize}
  />
{/if}
