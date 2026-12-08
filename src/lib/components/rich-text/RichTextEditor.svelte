<script lang="ts">
  import { Editor, type ChainedCommands, type Content } from "@tiptap/core";
  import { untrack, type Component } from "svelte";
  import type { Attachment } from "svelte/attachments";
  import type { ControlAttrs } from "formsnap";
  import BoldIcon from "@lucide/svelte/icons/bold";
  import Heading2Icon from "@lucide/svelte/icons/heading-2";
  import Heading3Icon from "@lucide/svelte/icons/heading-3";
  import Heading4Icon from "@lucide/svelte/icons/heading-4";
  import ItalicIcon from "@lucide/svelte/icons/italic";
  import ListIcon from "@lucide/svelte/icons/list";
  import ListOrderedIcon from "@lucide/svelte/icons/list-ordered";
  import MinusIcon from "@lucide/svelte/icons/minus";
  import Redo2Icon from "@lucide/svelte/icons/redo-2";
  import StrikethroughIcon from "@lucide/svelte/icons/strikethrough";
  import TextQuoteIcon from "@lucide/svelte/icons/text-quote";
  import UnderlineIcon from "@lucide/svelte/icons/underline";
  import Undo2Icon from "@lucide/svelte/icons/undo-2";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Separator } from "#lib/components/ui/separator/index.ts";
  import { richTextExtensions } from "#lib/rich-text.ts";
  import ImageButton from "./ImageButton.svelte";
  import LinkButton from "./LinkButton.svelte";

  type Props = ControlAttrs & {
    /** The Tiptap document, or `null` when there's no text. */
    value: Record<string, unknown> | null | undefined;
    /** Names the text box for screen readers, e.g. "Page content". */
    label: string;
  };

  let { value = $bindable(), label, ...control }: Props = $props();

  type Tool = {
    label: string;
    icon: Component;
    run: (chain: ChainedCommands) => ChainedCommands;
    /** Marks the button as pressed, e.g. bold while the cursor is in bold text. */
    isActive?: (editor: Editor) => boolean;
  };

  const heading = (level: 2 | 3 | 4, icon: Component): Tool => ({
    label: `Heading ${level}`,
    icon,
    run: (c) => c.toggleHeading({ level }),
    isActive: (e) => e.isActive("heading", { level })
  });

  const TOOLS: Tool[][] = [
    [
      { label: "Undo", icon: Undo2Icon, run: (c) => c.undo() },
      { label: "Redo", icon: Redo2Icon, run: (c) => c.redo() }
    ],
    [heading(2, Heading2Icon), heading(3, Heading3Icon), heading(4, Heading4Icon)],
    [
      {
        label: "Bold",
        icon: BoldIcon,
        run: (c) => c.toggleBold(),
        isActive: (e) => e.isActive("bold")
      },
      {
        label: "Italic",
        icon: ItalicIcon,
        run: (c) => c.toggleItalic(),
        isActive: (e) => e.isActive("italic")
      },
      {
        label: "Underline",
        icon: UnderlineIcon,
        run: (c) => c.toggleUnderline(),
        isActive: (e) => e.isActive("underline")
      },
      {
        label: "Strikethrough",
        icon: StrikethroughIcon,
        run: (c) => c.toggleStrike(),
        isActive: (e) => e.isActive("strike")
      }
    ],
    [
      {
        label: "Bulleted list",
        icon: ListIcon,
        run: (c) => c.toggleBulletList(),
        isActive: (e) => e.isActive("bulletList")
      },
      {
        label: "Numbered list",
        icon: ListOrderedIcon,
        run: (c) => c.toggleOrderedList(),
        isActive: (e) => e.isActive("orderedList")
      },
      {
        label: "Quote",
        icon: TextQuoteIcon,
        run: (c) => c.toggleBlockquote(),
        isActive: (e) => e.isActive("blockquote")
      },
      { label: "Divider", icon: MinusIcon, run: (c) => c.setHorizontalRule() }
    ]
  ];

  /**
   * Replaced after every change to the editor, including cursor moves, so the toolbar
   * reads the editor again. The editor itself is the same object throughout.
   */
  let current = $state.raw<{ editor: Editor }>();
  const editor = $derived(current?.editor);

  /** The text box's attributes: Formsnap's ids and ARIA links, plus our own. */
  function textboxAttributes(): Record<string, string> {
    const attributes: Record<string, string> = {
      role: "textbox",
      "aria-multiline": "true",
      "aria-label": label,
      class:
        "prose prose-neutral dark:prose-invert max-w-none min-h-72 px-3 py-2 text-sm outline-none"
    };
    for (const [key, attribute] of Object.entries(control)) {
      // `name` is for inputs that post: the document is sent as JSON instead.
      if (key !== "name" && typeof attribute === "string") attributes[key] = attribute;
    }
    return attributes;
  }

  const mount: Attachment<HTMLDivElement> = (element) => {
    const instance = new Editor({
      element,
      extensions: richTextExtensions,
      // Read once: from here on the editor holds the document and reports changes.
      content: (untrack(() => value) ?? null) as Content,
      editorProps: { attributes: untrack(textboxAttributes) },
      onTransaction: ({ editor }) => {
        current = { editor };
      },
      onUpdate: ({ editor }) => {
        value = editor.isEmpty ? null : editor.getJSON();
      }
    });
    current = { editor: instance };

    return () => instance.destroy();
  };

  // New errors or hints after a submit change the text box's ARIA attributes.
  $effect(() => {
    const attributes = textboxAttributes();
    editor?.setOptions({ editorProps: { attributes } });
  });

  const can = (tool: Tool) => (current ? tool.run(current.editor.can().chain()).run() : false);
  const isActive = (tool: Tool) => (current && tool.isActive?.(current.editor)) ?? false;
</script>

<div
  class="overflow-hidden rounded-md border border-input shadow-xs transition-[color,box-shadow] focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50 has-aria-invalid:border-destructive has-aria-invalid:ring-3 has-aria-invalid:ring-destructive/20 dark:bg-input/30"
>
  <!-- Clicking a button mustn't take focus from the text: keys typed meanwhile would be lost. -->
  <div
    role="toolbar"
    aria-label="Formatting"
    class="flex flex-wrap items-center gap-0.5 border-b border-input p-1"
    tabindex="-1"
    onmousedown={(event) => event.preventDefault()}
  >
    {#each TOOLS as group, index (index)}
      {#if index > 0}
        <Separator orientation="vertical" class="mx-1 data-[orientation=vertical]:h-5" />
      {/if}
      {#each group as tool (tool.label)}
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={tool.label}
          title={tool.label}
          aria-pressed={tool.isActive ? isActive(tool) : undefined}
          class="aria-pressed:bg-accent"
          disabled={!can(tool)}
          onclick={() => current && tool.run(current.editor.chain().focus()).run()}
        >
          <tool.icon />
        </Button>
      {/each}
    {/each}
    {#if current}
      <Separator orientation="vertical" class="mx-1 data-[orientation=vertical]:h-5" />
      <LinkButton editor={current.editor} active={current.editor.isActive("link")} />
      <ImageButton editor={current.editor} />
    {/if}
  </div>
  <div {@attach mount}></div>
</div>
