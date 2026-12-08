<script lang="ts">
  import { resolve } from "$app/paths";
  import MessageSquareQuoteIcon from "@lucide/svelte/icons/message-square-quote";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import StarIcon from "@lucide/svelte/icons/star";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import PublishStatusBadge from "#lib/components/PublishStatusBadge.svelte";
  import { Badge } from "#lib/components/ui/badge/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import * as Table from "#lib/components/ui/table/index.ts";
  import { countryName, formatDateTime } from "#lib/format.ts";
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
  <title>Testimonials | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">Testimonials</h1>
    <p class="text-sm text-muted-foreground">
      Patients' stories, published only with their written consent. Featured ones come first.
    </p>
  </div>
  <Button href={resolve("admin/testimonials/new")}>
    <PlusIcon data-icon="inline-start" />
    Add a testimonial
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Patient's name"
    aria-label="Search testimonials"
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
    <Button variant="ghost" href={resolve("admin/testimonials")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.testimonials.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <MessageSquareQuoteIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching testimonials" : "No testimonials yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear the filters."
          : "Add a patient's story once they've agreed to share it."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Patient</Table.Head>
          <Table.Head>Treatment and hospital</Table.Head>
          <Table.Head>Consent</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head>Updated</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.testimonials.items as item (item.id)}
          <Table.Row>
            <Table.Cell>
              <a
                href={resolve("/admin/(app)/testimonials/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {item.patientName}
              </a>
              {#if item.featured}
                <StarIcon
                  class="inline size-3.5 fill-current align-baseline"
                  aria-label="Featured"
                />
              {/if}
              {#if item.countryCode}
                <div class="text-muted-foreground">{countryName(item.countryCode)}</div>
              {/if}
            </Table.Cell>
            <Table.Cell>
              {#if item.treatment || item.hospital}
                <div>{item.treatment ?? "Any treatment"}</div>
                {#if item.hospital}
                  <div class="text-muted-foreground">{item.hospital}</div>
                {/if}
              {:else}
                <span class="text-muted-foreground">None</span>
              {/if}
            </Table.Cell>
            <Table.Cell>
              {#if item.hasConsent}
                <Badge variant="secondary">Given</Badge>
              {:else}
                <Badge variant="outline">Not yet</Badge>
              {/if}
            </Table.Cell>
            <Table.Cell><PublishStatusBadge status={item.status} /></Table.Cell>
            <Table.Cell class="text-muted-foreground">{formatDateTime(item.updatedAt)}</Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination
    total={data.testimonials.total}
    page={data.testimonials.page}
    pageSize={data.testimonials.pageSize}
  />
{/if}
