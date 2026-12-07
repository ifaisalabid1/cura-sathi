<script lang="ts">
  import { resolve } from "$app/paths";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import StarIcon from "@lucide/svelte/icons/star";
  import UserRoundIcon from "@lucide/svelte/icons/user-round";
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
  <title>Doctors | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">Doctors</h1>
    <p class="text-sm text-muted-foreground">
      Doctor profiles, each with a main hospital. Featured ones appear on the home page.
    </p>
  </div>
  <Button href={resolve("admin/doctors/new")}>
    <PlusIcon data-icon="inline-start" />
    Add a doctor
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Name"
    aria-label="Search doctors"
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
    <Button variant="ghost" href={resolve("admin/doctors")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.doctors.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <UserRoundIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching doctors" : "No doctors yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear the filters."
          : "Add their hospitals first, then the doctors."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Name</Table.Head>
          <Table.Head>Main hospital</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head>Updated</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.doctors.items as item (item.id)}
          <Table.Row>
            <Table.Cell>
              <a
                href={resolve("/admin/(app)/doctors/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {item.name}
              </a>
              {#if item.featured}
                <StarIcon
                  class="inline size-3.5 fill-current align-baseline"
                  aria-label="Featured"
                />
              {/if}
              <div class="text-muted-foreground">{publicPath.doctor(item.slug)}</div>
            </Table.Cell>
            <Table.Cell class={item.mainHospital ? "" : "text-muted-foreground"}>
              {item.mainHospital ?? "None yet"}
            </Table.Cell>
            <Table.Cell><PublishStatusBadge status={item.status} /></Table.Cell>
            <Table.Cell class="text-muted-foreground">{formatDateTime(item.updatedAt)}</Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination
    total={data.doctors.total}
    page={data.doctors.page}
    pageSize={data.doctors.pageSize}
  />
{/if}
