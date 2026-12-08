<script lang="ts">
  import { resolve } from "$app/paths";
  import HistoryIcon from "@lucide/svelte/icons/history";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import { AUDIT_ENTITY_LABELS, auditActionLabel, auditEntityLabel } from "#lib/audit.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import * as Table from "#lib/components/ui/table/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import { recordHref } from "#lib/record-links.ts";
  import type { PageProps } from "./$types";
  import { formatValue } from "./records.ts";

  let { data }: PageProps = $props();

  const types = Object.entries(AUDIT_ENTITY_LABELS);
  const filtered = $derived(Boolean(data.query.type));

  function submitOnChange(event: Event & { currentTarget: HTMLSelectElement }) {
    event.currentTarget.form?.requestSubmit();
  }
</script>

<svelte:head>
  <title>Audit log | Bondhu Care admin</title>
</svelte:head>

<div>
  <h1 class="text-2xl font-semibold">Audit log</h1>
  <p class="text-sm text-muted-foreground">
    Every change staff made, newest first. Entries can't be edited or deleted.
  </p>
</div>

<ListFilters>
  <NativeSelect.Root
    name="type"
    value={data.query.type ?? ""}
    onchange={submitOnChange}
    aria-label="Kind of record"
  >
    <NativeSelect.Option value="">All records</NativeSelect.Option>
    {#each types as [value, label] (value)}
      <NativeSelect.Option {value}>{label}</NativeSelect.Option>
    {/each}
  </NativeSelect.Root>
  {#if filtered}
    <Button variant="ghost" href={resolve("admin/audit-log")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.entries.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <HistoryIcon />
      </Empty.Media>
      <Empty.Title>No changes yet</Empty.Title>
      <Empty.Description>
        {filtered ? "Nothing of this kind has changed yet." : "Changes appear here as staff work."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>When</Table.Head>
          <Table.Head>Who</Table.Head>
          <Table.Head>Action</Table.Head>
          <Table.Head>Record</Table.Head>
          <Table.Head>Changes</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.entries.items as entry (entry.id)}
          {@const href = entry.action.endsWith(".delete")
            ? undefined
            : recordHref(entry.entityType, entry.entityId)}
          {@const changes = Object.entries(entry.changes ?? {})}
          <Table.Row class="align-top">
            <Table.Cell class="text-muted-foreground">{formatDateTime(entry.createdAt)}</Table.Cell>
            <Table.Cell class={entry.actor ? "" : "text-muted-foreground"}>
              {entry.actor ?? "Former staff"}
            </Table.Cell>
            <Table.Cell>{auditActionLabel(entry.action)}</Table.Cell>
            <Table.Cell>
              {#if href}
                <a {href} class="font-medium underline-offset-4 hover:underline">
                  {auditEntityLabel(entry.entityType)}
                </a>
              {:else}
                {auditEntityLabel(entry.entityType)}
              {/if}
            </Table.Cell>
            <Table.Cell class="max-w-lg whitespace-normal">
              {#if entry.changes === null}
                <span class="text-muted-foreground">Details removed for privacy.</span>
              {:else if changes.length === 0}
                <span class="text-muted-foreground">None recorded.</span>
              {:else}
                <details>
                  <summary class="cursor-pointer">
                    {changes.map(([field]) => field).join(", ")}
                  </summary>
                  <dl class="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1">
                    {#each changes as [field, { from, to }] (field)}
                      <dt class="text-muted-foreground">{field}</dt>
                      <dd class="break-all">{formatValue(from)} → {formatValue(to)}</dd>
                    {/each}
                  </dl>
                </details>
              {/if}
            </Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination
    total={data.entries.total}
    page={data.entries.page}
    pageSize={data.entries.pageSize}
  />
{/if}
