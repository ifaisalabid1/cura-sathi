<script lang="ts">
  import type { Snippet } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";

  let { children }: { children: Snippet } = $props();

  /** Shows the first page of results, with only the filters that have a value in the URL. */
  async function apply(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault();

    const filters = [...new FormData(event.currentTarget)]
      .map(([name, value]) => [name, typeof value === "string" ? value.trim() : ""])
      .filter(([, value]) => value !== "");
    const query = new URLSearchParams(filters).toString();
    const { pathname } = page.url;

    // The same page with a new query: `pathname` already includes any base path.
    // eslint-disable-next-line svelte/no-navigation-without-resolve
    await goto(query ? `${pathname}?${query}` : pathname, { reset: false });
  }
</script>

<form method="GET" role="search" class="flex flex-wrap items-center gap-2" onsubmit={apply}>
  {@render children()}
</form>
