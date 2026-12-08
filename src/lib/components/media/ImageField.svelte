<script lang="ts">
  import type { ControlAttrs } from "formsnap";
  import ImagePlusIcon from "@lucide/svelte/icons/image-plus";
  import { toast } from "svelte-sonner";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Skeleton } from "#lib/components/ui/skeleton/index.ts";
  import { imageUrl } from "#lib/media.ts";
  import type { LibraryImage } from "#lib/media-library.ts";
  import { isMissing, knownImage, loadImages } from "./library.svelte.ts";
  import MediaLibraryDialog from "./MediaLibraryDialog.svelte";

  type Props = ControlAttrs & {
    /** The chosen image's id, or `null` for none. */
    value: string | null | undefined;
    /** From `FormField`: each button is named with the field, e.g. "Change Logo". */
    labelId: string;
  };

  let { value = $bindable(), labelId, ...control }: Props = $props();

  const uid = $props.id();

  let open = $state(false);

  const image = $derived(value ? knownImage(value) : undefined);

  function choose([chosen]: LibraryImage[]) {
    value = chosen.id;
  }

  $effect(() => {
    if (!value) return;
    loadImages([value]).catch((err: unknown) => {
      toast.error(err instanceof Error ? err.message : "The image couldn't be loaded.");
    });
  });
</script>

<!-- One wrapper: the field stretches its direct children to full width. -->
<div class="flex items-center gap-3">
  {#if value}
    {#if image}
      <img
        src={imageUrl(image.key, { width: 240 })}
        alt={image.alt ?? ""}
        class="size-24 shrink-0 rounded-md border bg-muted object-cover"
      />
    {:else if isMissing(value)}
      <div
        class="flex size-24 shrink-0 items-center justify-center rounded-md border border-dashed p-2 text-center text-xs text-muted-foreground"
      >
        Not in the library
      </div>
    {:else}
      <Skeleton class="size-24 shrink-0" />
    {/if}
    <div class="flex min-w-0 flex-col gap-2">
      <span class="line-clamp-2 text-sm">
        {image?.alt ?? (isMissing(value) ? "It was deleted. Choose another image." : "")}
      </span>
      <div class="flex gap-2">
        <Button
          {...control}
          aria-labelledby="{uid}-change {labelId}"
          variant="outline"
          size="sm"
          onclick={() => (open = true)}
        >
          <span id="{uid}-change">Change</span>
        </Button>
        <Button
          aria-labelledby="{uid}-remove {labelId}"
          variant="ghost"
          size="sm"
          onclick={() => (value = null)}
        >
          <span id="{uid}-remove">Remove</span>
        </Button>
      </div>
    </div>
  {:else}
    <Button
      {...control}
      aria-labelledby="{uid}-choose {labelId}"
      variant="outline"
      onclick={() => (open = true)}
    >
      <ImagePlusIcon data-icon="inline-start" />
      <span id="{uid}-choose">Choose an image</span>
    </Button>
  {/if}
</div>

<MediaLibraryDialog bind:open onchoose={choose} />
