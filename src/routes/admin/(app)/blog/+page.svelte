<script lang="ts">
  import { resolve } from "$app/paths";
  import NewspaperIcon from "@lucide/svelte/icons/newspaper";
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
  <title>Blog | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">Blog</h1>
    <p class="text-sm text-muted-foreground">
      Articles for patients. The newest changes are at the top.
    </p>
  </div>
  <Button href={resolve("admin/blog/new")}>
    <PlusIcon data-icon="inline-start" />
    Write a post
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Title"
    aria-label="Search posts"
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
    <Button variant="ghost" href={resolve("admin/blog")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.posts.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <NewspaperIcon />
      </Empty.Media>
      <Empty.Title>{filtered ? "No matching posts" : "No posts yet"}</Empty.Title>
      <Empty.Description>
        {filtered
          ? "Try a different search, or clear the filters."
          : "Write the first one: it starts as a draft."}
      </Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Title</Table.Head>
          <Table.Head>Speciality</Table.Head>
          <Table.Head>Author</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head>Updated</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.posts.items as item (item.id)}
          <Table.Row>
            <Table.Cell>
              <a
                href={resolve("/admin/(app)/blog/[id=uuid]", { id: item.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {item.title}
              </a>
              <div class="text-muted-foreground">{publicPath.blogPost(item.slug)}</div>
            </Table.Cell>
            <Table.Cell class={item.speciality ? "" : "text-muted-foreground"}>
              {item.speciality ?? "None"}
            </Table.Cell>
            <Table.Cell class={item.author ? "" : "text-muted-foreground"}>
              {item.author ?? "Former staff"}
            </Table.Cell>
            <Table.Cell>
              <PublishStatusBadge status={item.status} />
              {#if item.publishedAt}
                <div class="mt-1 text-muted-foreground">
                  First published {formatDateTime(item.publishedAt)}
                </div>
              {/if}
            </Table.Cell>
            <Table.Cell class="text-muted-foreground">{formatDateTime(item.updatedAt)}</Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination total={data.posts.total} page={data.posts.page} pageSize={data.posts.pageSize} />
{/if}
