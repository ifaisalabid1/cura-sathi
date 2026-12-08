<script lang="ts">
  import type { ControlAttrs } from "formsnap";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import ArrowRightIcon from "@lucide/svelte/icons/arrow-right";
  import ImagePlusIcon from "@lucide/svelte/icons/image-plus";
  import XIcon from "@lucide/svelte/icons/x";
  import { toast } from "svelte-sonner";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Skeleton } from "#lib/components/ui/skeleton/index.ts";
  import { imageUrl } from "#lib/media.ts";
  import type { LibraryImage } from "#lib/media-library.ts";
  import { isMissing, knownImage, loadImages } from "./library.svelte.ts";
  import MediaLibraryDialog from "./MediaLibraryDialog.svelte";

  type Props = ControlAttrs & {
    /** The chosen images' ids, in display order. */
    value: string[] | undefined;
    max: number;
    /** From `FormField`: the add button is named with the field, e.g. "Add images Gallery". */
    labelId: string;
  };

  let { value = $bindable(), max, labelId, ...control }: Props = $props();

  const uid = $props.id();

  let open = $state(false);

  const ids = $derived(value ?? []);

  $effect(() => {
    loadImages(ids).catch((err: unknown) => {
      toast.error(err instanceof Error ? err.message : "The images couldn't be loaded.");
    });
  });

  function move(index: number, by: -1 | 1) {
    const next = [...ids];
    [next[index], next[index + by]] = [next[index + by], next[index]];
    value = next;
  }

  /** Adds the new ones at the end, up to the limit. */
  function add(images: LibraryImage[]) {
    const fresh = images.map(({ id }) => id).filter((id) => !ids.includes(id));
    value = [...ids, ...fresh].slice(0, max);
    if (ids.length + fresh.length > max) toast.info(`A gallery holds up to ${max} images.`);
  }
</script>

<div class="flex flex-col gap-3">
  {#if ids.length > 0}
    <ul class="grid grid-cols-3 gap-3 sm:grid-cols-4 lg:grid-cols-5">
      {#each ids as id, index (id)}
        {@const image = knownImage(id)}
        <li class="flex flex-col gap-1">
          {#if image}
            <img
              src={imageUrl(image.key, { width: 240 })}
              alt={image.alt ?? ""}
              class="aspect-square w-full rounded-md border bg-muted object-cover"
            />
          {:else if isMissing(id)}
            <div
              class="flex aspect-square items-center justify-center rounded-md border border-dashed p-2 text-center text-xs text-muted-foreground"
            >
              Not in the library
            </div>
          {:else}
            <Skeleton class="aspect-square w-full" />
          {/if}
          <div class="flex justify-center gap-0.5">
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Move image {index + 1} earlier"
              disabled={index === 0}
              onclick={() => move(index, -1)}
            >
              <ArrowLeftIcon />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Move image {index + 1} later"
              disabled={index === ids.length - 1}
              onclick={() => move(index, 1)}
            >
              <ArrowRightIcon />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Remove image {index + 1}"
              onclick={() => (value = ids.filter((other) => other !== id))}
            >
              <XIcon />
            </Button>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
  <Button
    {...control}
    aria-labelledby="{uid}-add {labelId}"
    variant="outline"
    class="self-start"
    disabled={ids.length >= max}
    onclick={() => (open = true)}
  >
    <ImagePlusIcon data-icon="inline-start" />
    <span id="{uid}-add">Add images</span>
  </Button>
</div>

<MediaLibraryDialog bind:open multiple onchoose={add} />
