<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ImagesIcon from "@lucide/svelte/icons/images";
  import { adminForm } from "#lib/admin-form.ts";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import UploadImageForm from "#lib/components/media/UploadImageForm.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { formatFileSize } from "#lib/format.ts";
  import { imageUrl } from "#lib/media.ts";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const uploadForm = adminForm(untrack(() => data.uploadForm));
  const filtered = $derived(Boolean(data.query.q));
</script>

<svelte:head>
  <title>Media | Bondhu Care admin</title>
</svelte:head>

<div>
  <h1 class="text-2xl font-semibold">Media</h1>
  <p class="text-sm text-muted-foreground">
    Images for the website: hospital photos, doctor portraits, blog covers and more.
  </p>
</div>

<div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
  <div class="flex flex-col gap-4">
    <ListFilters>
      <Input
        type="search"
        name="q"
        value={data.query.q}
        placeholder="Alt text or file name"
        aria-label="Search images"
        class="w-full sm:w-72"
      />
      <Button type="submit" variant="secondary">Search</Button>
      {#if filtered}
        <Button variant="ghost" href={resolve("admin/media")}>Clear</Button>
      {/if}
    </ListFilters>

    {#if data.images.items.length === 0}
      <Empty.Root class="border">
        <Empty.Header>
          <Empty.Media variant="icon">
            <ImagesIcon />
          </Empty.Media>
          <Empty.Title>{filtered ? "No matching images" : "No images yet"}</Empty.Title>
          <Empty.Description>
            {filtered ? "Try a different search, or clear it." : "Upload the first one."}
          </Empty.Description>
        </Empty.Header>
      </Empty.Root>
    {:else}
      <ul class="grid grid-cols-2 gap-4 sm:grid-cols-3 xl:grid-cols-4">
        {#each data.images.items as image (image.id)}
          <li>
            <a
              href={resolve("/admin/(app)/media/[id=uuid]", { id: image.id })}
              class="flex flex-col gap-2 rounded-md border p-2 hover:bg-muted"
            >
              <img
                src={imageUrl(image.key, { width: 400 })}
                alt={image.alt ?? ""}
                width={image.width}
                height={image.height}
                loading="lazy"
                class="aspect-square w-full rounded-sm bg-muted object-cover"
              />
              <span class="line-clamp-2 text-sm">{image.alt}</span>
              <span class="text-xs text-muted-foreground">
                {image.width} × {image.height} · {formatFileSize(image.sizeBytes)}
              </span>
            </a>
          </li>
        {/each}
      </ul>
      <ListPagination
        total={data.images.total}
        page={data.images.page}
        pageSize={data.images.pageSize}
      />
    {/if}
  </div>

  <Card.Root class="lg:sticky lg:top-4">
    <Card.Header>
      <Card.Title>Upload an image</Card.Title>
      <Card.Description>
        It appears on the website only once you pick it for a page.
      </Card.Description>
    </Card.Header>
    <Card.Content>
      <UploadImageForm form={uploadForm} action="?/upload" />
    </Card.Content>
  </Card.Root>
</div>
