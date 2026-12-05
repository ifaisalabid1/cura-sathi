<script lang="ts">
  import { enhance, type SubmitFunction } from "$app/forms";
  import { toast } from "svelte-sonner";
  import PublishStatusBadge from "#lib/components/PublishStatusBadge.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import type { PublishStatus } from "#lib/publishing.ts";

  type Props = {
    status: PublishStatus;
    /** When it was first published, if ever. */
    publishedAt: Date | null;
    /** The page has unsaved edits. Publishing uses the saved version, so they're saved first. */
    dirty: boolean;
  };

  let { status, publishedAt, dirty }: Props = $props();

  type Move = { to: PublishStatus; label: string; variant: "default" | "outline" };

  const MOVES: Record<PublishStatus, Move[]> = {
    draft: [
      { to: "published", label: "Publish", variant: "default" },
      { to: "archived", label: "Archive", variant: "outline" }
    ],
    published: [
      { to: "draft", label: "Unpublish", variant: "outline" },
      { to: "archived", label: "Archive", variant: "outline" }
    ],
    archived: [{ to: "draft", label: "Restore as a draft", variant: "outline" }]
  };

  const DONE: Record<PublishStatus, string> = {
    published: "Published: it's on the website now.",
    draft: "Moved to drafts: it's off the website.",
    archived: "Archived: it's off the website."
  };

  /** The status being moved to while the request runs. */
  let pending = $state<PublishStatus | null>(null);

  const summary = $derived.by(() => {
    const first = publishedAt ? ` First published ${formatDateTime(publishedAt)}.` : "";
    if (status === "published") return `On the website.${first}`;
    if (status === "archived") return `Off the website, kept for the record.${first}`;
    return publishedAt ? `Off the website.${first}` : "Not on the website yet. Only staff see it.";
  });

  /** The `status` action returns nothing on success and `{ error }` on failure. */
  function moveTo(to: PublishStatus): SubmitFunction<undefined, { error: string }> {
    return () => {
      pending = to;
      return async ({ result, update }) => {
        if (result.type === "failure") {
          toast.error(result.data?.error ?? "The status couldn't be changed.");
        } else {
          if (result.type === "success") toast.success(DONE[to]);
          await update();
        }
        pending = null;
      };
    };
  }
</script>

<Card.Root>
  <Card.Header>
    <Card.Title class="flex items-center gap-2">
      Status <PublishStatusBadge {status} />
    </Card.Title>
    <Card.Description>{summary}</Card.Description>
  </Card.Header>
  <Card.Content class="flex flex-col gap-3">
    <div class="flex flex-wrap gap-2">
      {#each MOVES[status] as move (move.to)}
        <form method="POST" action="?/status" use:enhance={moveTo(move.to)}>
          <input type="hidden" name="status" value={move.to} />
          <Button type="submit" variant={move.variant} disabled={dirty || pending !== null}>
            {#if pending === move.to}<Spinner data-icon="inline-start" />{/if}
            {move.label}
          </Button>
        </form>
      {/each}
    </div>
    {#if dirty}
      <p class="text-sm text-muted-foreground">Save your changes first.</p>
    {/if}
  </Card.Content>
</Card.Root>
