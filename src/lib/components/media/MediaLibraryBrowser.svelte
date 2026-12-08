<script lang="ts">
  import { resolve } from "$app/paths";
  import CheckIcon from "@lucide/svelte/icons/check";
  import { defaults } from "sveltekit-superforms";
  import { zod4 } from "sveltekit-superforms/adapters";
  import { adminForm } from "#lib/admin-form.ts";
  import * as Alert from "#lib/components/ui/alert/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Dialog from "#lib/components/ui/dialog/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Skeleton } from "#lib/components/ui/skeleton/index.ts";
  import { imageUrl } from "#lib/media.ts";
  import { uploadImageInput, type LibraryImage } from "#lib/media-library.ts";
  import { rememberImages, searchImages } from "./library.svelte.ts";
  import UploadImageForm from "./UploadImageForm.svelte";

  type Props = {
    /** Pick several, e.g. for a gallery. Otherwise one click chooses. */
    multiple: boolean;
    onchoose: (images: LibraryImage[]) => void;
  };

  let { multiple, onchoose }: Props = $props();

  // Each browser has its own upload form: a page can hold several pickers.
  const uid = $props.id();

  /** What's typed in the search box, and what was last searched for. */
  let typed = $state("");
  let term = $state("");
  let page = $state(1);
  /** Bumped to fetch the same page again, e.g. after an upload. */
  let fetches = $state(0);
  let selected = $state.raw<LibraryImage[]>([]);

  const results = $derived.by(() => {
    void fetches;
    return searchImages(term, page);
  });

  function search(event: SubmitEvent) {
    event.preventDefault();
    term = typed.trim();
    page = 1;
  }

  function pick(image: LibraryImage) {
    if (!multiple) return onchoose([image]);

    selected = selected.some(({ id }) => id === image.id)
      ? selected.filter(({ id }) => id !== image.id)
      : [...selected, image];
  }

  const uploadForm = adminForm(defaults(zod4(uploadImageInput)), {
    id: `library-upload-${uid}`,
    // The page around the picker has nothing to reload.
    invalidateAll: false,
    onUpdate({ form, result }) {
      if (!form.valid || result.type !== "success") return;

      // The `upload` action of the media page sends the new image back.
      const { image } = result.data as { image: LibraryImage };
      rememberImages([image]);
      if (!multiple) return onchoose([image]);

      // Show it, picked, at the top of the newest images.
      selected = [...selected, image];
      typed = term = "";
      page = 1;
      fetches += 1;
    }
  });
</script>

{#snippet placeholder()}
  <div class="grid grid-cols-3 gap-3 sm:grid-cols-4">
    {#each { length: 8 }, index (index)}
      <Skeleton class="aspect-square w-full" />
    {/each}
  </div>
{/snippet}

<div class="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_16rem]">
  <div class="flex flex-col gap-4">
    <form class="flex gap-2" onsubmit={search}>
      <Input
        type="search"
        bind:value={typed}
        placeholder="Alt text or file name"
        aria-label="Search images"
      />
      <Button type="submit" variant="secondary">Search</Button>
    </form>

    {#await results}
      {@render placeholder()}
    {:then result}
      {@const pageCount = Math.max(1, Math.ceil(result.total / result.pageSize))}
      {#if result.items.length === 0}
        <p class="text-sm text-muted-foreground">
          {term ? "No images match. Try other words." : "No images yet. Upload one."}
        </p>
      {:else}
        <ul class="grid grid-cols-3 gap-3 sm:grid-cols-4">
          {#each result.items as image (image.id)}
            {@const position = selected.findIndex(({ id }) => id === image.id)}
            <li>
              <button
                type="button"
                class="relative flex w-full flex-col gap-1 rounded-md border p-1.5 text-start hover:bg-muted aria-pressed:ring-2 aria-pressed:ring-primary"
                aria-pressed={multiple ? position >= 0 : undefined}
                onclick={() => pick(image)}
              >
                <img
                  src={imageUrl(image.key, { width: 300 })}
                  alt=""
                  loading="lazy"
                  class="aspect-square w-full rounded-sm bg-muted object-cover"
                />
                <span class="line-clamp-2 text-xs">{image.alt}</span>
                {#if position >= 0}
                  <span
                    class="absolute top-2.5 right-2.5 flex size-6 items-center justify-center rounded-full bg-primary text-xs text-primary-foreground"
                  >
                    {position + 1}
                  </span>
                {/if}
              </button>
            </li>
          {/each}
        </ul>
        {#if pageCount > 1}
          <div class="flex items-center justify-between gap-2 text-sm">
            <Button
              variant="outline"
              size="sm"
              disabled={result.page <= 1}
              onclick={() => (page = result.page - 1)}
            >
              Newer
            </Button>
            <span class="text-muted-foreground">Page {result.page} of {pageCount}</span>
            <Button
              variant="outline"
              size="sm"
              disabled={result.page >= pageCount}
              onclick={() => (page = result.page + 1)}
            >
              Older
            </Button>
          </div>
        {/if}
      {/if}
    {:catch}
      <Alert.Root variant="destructive">
        <Alert.Description>
          The library couldn't be loaded. Check your connection and search again.
        </Alert.Description>
      </Alert.Root>
    {/await}
  </div>

  <section class="flex flex-col gap-3 rounded-md border p-4" aria-labelledby="{uid}-upload">
    <h3 id="{uid}-upload" class="font-medium">Upload a new image</h3>
    <UploadImageForm form={uploadForm} action="{resolve('/admin/(app)/media')}?/upload" />
  </section>
</div>

{#if multiple}
  <Dialog.Footer>
    <Dialog.Close>
      {#snippet child({ props })}
        <Button {...props} variant="ghost">Cancel</Button>
      {/snippet}
    </Dialog.Close>
    <Button disabled={selected.length === 0} onclick={() => onchoose(selected)}>
      <CheckIcon data-icon="inline-start" />
      {selected.length === 1 ? "Add 1 image" : `Add ${selected.length} images`}
    </Button>
  </Dialog.Footer>
{/if}
