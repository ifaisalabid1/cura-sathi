<script lang="ts">
  import { resolve } from "$app/paths";
  import InboxIcon from "@lucide/svelte/icons/inbox";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import * as Table from "#lib/components/ui/table/index.ts";
  import { caseNumber, STATUS_LABELS, type EnquiryStatus } from "#lib/enquiry-workflow.ts";
  import { countryName, formatDateTime } from "#lib/format.ts";
  import { can } from "#lib/permissions.ts";
  import StatusBadge from "./StatusBadge.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const statuses = Object.entries(STATUS_LABELS) as [EnquiryStatus, string][];
  const filtered = $derived(Boolean(data.query.q || data.query.status || data.query.assignee));

  function submitOnChange(event: Event & { currentTarget: HTMLSelectElement }) {
    event.currentTarget.form?.requestSubmit();
  }
</script>

<svelte:head>
  <title>Enquiries | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <h1 class="text-2xl font-semibold">Enquiries</h1>
  {#if can(data.user.role, { enquiry: ["update"] })}
    <Button href={resolve("admin/enquiries/new")}>
      <PlusIcon data-icon="inline-start" />
      Log an enquiry
    </Button>
  {/if}
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Name, email, phone or case number"
    aria-label="Search enquiries"
    class="w-full sm:w-72"
  />
  <NativeSelect.Root
    name="status"
    value={data.query.status ?? ""}
    onchange={submitOnChange}
    aria-label="Status"
  >
    <NativeSelect.Option value="">All but spam</NativeSelect.Option>
    {#each statuses as [value, label] (value)}
      <NativeSelect.Option {value}>{label}</NativeSelect.Option>
    {/each}
  </NativeSelect.Root>
  <NativeSelect.Root
    name="assignee"
    value={data.query.assignee ?? ""}
    onchange={submitOnChange}
    aria-label="Assigned to"
  >
    <NativeSelect.Option value="">Anyone</NativeSelect.Option>
    <NativeSelect.Option value="me">Me</NativeSelect.Option>
    <NativeSelect.Option value="unassigned">Unassigned</NativeSelect.Option>
    {#each data.handlers as handler (handler.id)}
      <NativeSelect.Option value={handler.id}>{handler.name}</NativeSelect.Option>
    {/each}
  </NativeSelect.Root>
  <Button type="submit" variant="secondary">Search</Button>
  {#if filtered}
    <Button variant="ghost" href={resolve("admin/enquiries")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.enquiries.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <InboxIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching enquiries" : "No enquiries yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear the filters."
          : "Enquiries from the website appear here."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Case</Table.Head>
          <Table.Head>Patient</Table.Head>
          <Table.Head>Treatment</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head>Assigned to</Table.Head>
          <Table.Head>Received</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.enquiries.items as item (item.id)}
          <Table.Row>
            <Table.Cell>
              <a
                href={resolve("/admin/(app)/enquiries/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {caseNumber(item.number)}
              </a>
            </Table.Cell>
            <Table.Cell>
              <div class="font-medium">{item.fullName}</div>
              <div class="text-muted-foreground">{countryName(item.countryCode)}</div>
            </Table.Cell>
            <Table.Cell>{item.treatment ?? "General"}</Table.Cell>
            <Table.Cell><StatusBadge status={item.status} /></Table.Cell>
            <Table.Cell class={item.assignee ? "" : "text-muted-foreground"}>
              {item.assignee ?? "Unassigned"}
            </Table.Cell>
            <Table.Cell class="text-muted-foreground">{formatDateTime(item.createdAt)}</Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination
    total={data.enquiries.total}
    page={data.enquiries.page}
    pageSize={data.enquiries.pageSize}
  />
{/if}
