<script lang="ts">
  import * as Dialog from "#lib/components/ui/dialog/index.ts";
  import type { LibraryImage } from "#lib/media-library.ts";
  import MediaLibraryBrowser from "./MediaLibraryBrowser.svelte";

  type Props = {
    open: boolean;
    /** Pick several, e.g. for a gallery. Otherwise one click chooses. */
    multiple?: boolean;
    onchoose: (images: LibraryImage[]) => void;
  };

  let { open = $bindable(), multiple = false, onchoose }: Props = $props();

  function choose(images: LibraryImage[]) {
    onchoose(images);
    open = false;
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="max-h-[90vh] overflow-y-auto sm:max-w-5xl">
    <Dialog.Header>
      <Dialog.Title>Media library</Dialog.Title>
      <Dialog.Description>
        {multiple
          ? "Pick images in the order you want them, then add them."
          : "Click an image to choose it, or upload a new one."}
      </Dialog.Description>
    </Dialog.Header>
    <!-- The content mounts each time the dialog opens: the newest images, nothing picked. -->
    <MediaLibraryBrowser {multiple} onchoose={choose} />
  </Dialog.Content>
</Dialog.Root>
