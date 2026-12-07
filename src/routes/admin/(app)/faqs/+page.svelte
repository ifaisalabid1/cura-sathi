<script lang="ts">
  import { resolve } from "$app/paths";
  import CircleQuestionMarkIcon from "@lucide/svelte/icons/circle-question-mark";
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
  <title>FAQs | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">FAQs</h1>
    <p class="text-sm text-muted-foreground">
      Questions and answers, each shown on one page or on the general FAQ page.
    </p>
  </div>
  <Button href={resolve("admin/faqs/new")}>
    <PlusIcon data-icon="inline-start" />
    Add a question
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Question"
    aria-label="Search questions"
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
    <Button variant="ghost" href={resolve("admin/faqs")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.faqs.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <CircleQuestionMarkIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching questions" : "No questions yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear the filters."
          : "Add the questions patients ask most."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Question</Table.Head>
          <Table.Head>Shown on</Table.Head>
          <Table.Head class="text-right">Order</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head>Updated</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.faqs.items as item (item.id)}
          <Table.Row>
            <Table.Cell class="max-w-md whitespace-normal">
              <a
                href={resolve("/admin/(app)/faqs/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {item.question}
              </a>
            </Table.Cell>
            <Table.Cell class={item.page ? "" : "text-muted-foreground"}>
              {item.page ?? "General FAQ page"}
            </Table.Cell>
            <Table.Cell class="text-right tabular-nums">{item.sortOrder}</Table.Cell>
            <Table.Cell><PublishStatusBadge status={item.status} /></Table.Cell>
            <Table.Cell class="text-muted-foreground">{formatDateTime(item.updatedAt)}</Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination total={data.faqs.total} page={data.faqs.page} pageSize={data.faqs.pageSize} />
{/if}
