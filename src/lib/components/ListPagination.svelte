<script lang="ts">
  import { goto } from "$app/navigation";
  import { page as current } from "$app/state";
  import * as Pagination from "#lib/components/ui/pagination/index.ts";

  let { total, page, pageSize }: { total: number; page: number; pageSize: number } = $props();

  const first = $derived((page - 1) * pageSize + 1);
  const last = $derived(Math.min(page * pageSize, total));

  /** Keeps the current filters and changes only the page. */
  async function show(next: number) {
    const filters = [...current.url.searchParams].filter(([name]) => name !== "page");
    if (next > 1) filters.push(["page", String(next)]);
    const query = new URLSearchParams(filters).toString();
    const { pathname } = current.url;

    // The same page with a new query: `pathname` already includes any base path.
    // eslint-disable-next-line svelte/no-navigation-without-resolve
    await goto(query ? `${pathname}?${query}` : pathname);
  }
</script>

{#if total > pageSize}
  <div class="flex flex-col items-center gap-2 sm:flex-row sm:justify-between">
    <p class="text-sm text-muted-foreground">Showing {first}–{last} of {total}</p>
    <Pagination.Root
      count={total}
      perPage={pageSize}
      {page}
      onPageChange={show}
      class="sm:mx-0 sm:w-auto"
    >
      {#snippet children({ pages, currentPage })}
        <Pagination.Content>
          <Pagination.Item>
            <Pagination.Previous />
          </Pagination.Item>
          {#each pages as item (item.key)}
            <Pagination.Item>
              {#if item.type === "ellipsis"}
                <Pagination.Ellipsis />
              {:else}
                <Pagination.Link page={item} isActive={currentPage === item.value}>
                  {item.value}
                </Pagination.Link>
              {/if}
            </Pagination.Item>
          {/each}
          <Pagination.Item>
            <Pagination.Next />
          </Pagination.Item>
        </Pagination.Content>
      {/snippet}
    </Pagination.Root>
  </div>
{/if}
