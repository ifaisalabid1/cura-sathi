<script lang="ts">
  import type { Editor } from "@tiptap/core";
  import LinkIcon from "@lucide/svelte/icons/link";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Label } from "#lib/components/ui/label/index.ts";
  import * as Popover from "#lib/components/ui/popover/index.ts";
  import { linkHref } from "./links.ts";

  type Props = {
    editor: Editor;
    /** The cursor is inside a link. */
    active: boolean;
  };

  let { editor, active }: Props = $props();

  let open = $state(false);
  let href = $state("");
  let error = $state("");

  /** Starts from the link under the cursor, if there is one. */
  function onOpenChange(next: boolean) {
    if (!next) return;
    const current: unknown = editor.getAttributes("link").href;
    href = typeof current === "string" ? current : "";
    error = "";
  }

  function apply(event: SubmitEvent) {
    event.preventDefault();

    if (!href.trim()) {
      remove();
      return;
    }

    const link = linkHref(href);
    if (!link) {
      error =
        "Use a web address, a page path such as /treatments/knee-replacement, mailto: or tel:.";
      return;
    }

    const chain = editor.chain().focus();
    // With nothing selected, the address itself becomes the link text.
    const done =
      editor.state.selection.empty && !active
        ? chain
            .insertContent({
              type: "text",
              text: link,
              marks: [{ type: "link", attrs: { href: link } }]
            })
            .run()
        : chain.extendMarkRange("link").setLink({ href: link }).run();

    if (done) open = false;
    else error = "This link can't be used.";
  }

  /** Gives focus back to the text, not to the link button. */
  function returnFocus(event: Event) {
    event.preventDefault();
    editor.commands.focus();
  }

  function remove() {
    editor.chain().focus().extendMarkRange("link").unsetLink().run();
    open = false;
  }
</script>

<Popover.Root bind:open {onOpenChange}>
  <Popover.Trigger>
    {#snippet child({ props })}
      <Button
        {...props}
        variant="ghost"
        size="icon-sm"
        aria-label="Link"
        title="Link"
        aria-pressed={active}
        class="aria-pressed:bg-accent"
      >
        <LinkIcon />
      </Button>
    {/snippet}
  </Popover.Trigger>
  <Popover.Content align="start" class="w-80" onCloseAutoFocus={returnFocus}>
    <!-- The content is rendered at the end of the page, outside the page's form. -->
    <form class="flex flex-col gap-3" onsubmit={apply}>
      <div class="flex flex-col gap-2">
        <Label for="rich-text-link">Link to</Label>
        <Input
          id="rich-text-link"
          bind:value={href}
          placeholder="https://… or /treatments/…"
          autocomplete="off"
          spellcheck={false}
          aria-invalid={error ? "true" : undefined}
          aria-describedby={error ? "rich-text-link-error" : undefined}
        />
        {#if error}
          <p id="rich-text-link-error" class="text-sm text-destructive">{error}</p>
        {/if}
      </div>
      <div class="flex gap-2">
        <Button type="submit" size="sm">Apply</Button>
        {#if active}
          <Button type="button" size="sm" variant="outline" onclick={remove}>Remove link</Button>
        {/if}
      </div>
    </form>
  </Popover.Content>
</Popover.Root>
