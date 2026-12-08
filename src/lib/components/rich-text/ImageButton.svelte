<script lang="ts">
  import type { Editor } from "@tiptap/core";
  import ImageIcon from "@lucide/svelte/icons/image";
  import MediaLibraryDialog from "#lib/components/media/MediaLibraryDialog.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { mediaFileUrl } from "#lib/media.ts";
  import type { LibraryImage } from "#lib/media-library.ts";

  let { editor }: { editor: Editor } = $props();

  let open = $state(false);

  /**
   * Places the image at the cursor, with its library alt text. The server keeps the file's
   * address and serves it resized on public pages.
   */
  function insert([image]: LibraryImage[]) {
    editor
      .chain()
      .focus()
      .setImage({
        src: mediaFileUrl(image.key),
        alt: image.alt ?? "",
        width: image.width ?? undefined,
        height: image.height ?? undefined
      })
      .run();
  }
</script>

<Button
  variant="ghost"
  size="icon-sm"
  aria-label="Insert image"
  title="Insert image"
  onclick={() => (open = true)}
>
  <ImageIcon />
</Button>

<MediaLibraryDialog bind:open onchoose={insert} />
