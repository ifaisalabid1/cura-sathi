<script lang="ts">
  import { enhance, type SubmitFunction } from "$app/forms";
  import { toast } from "svelte-sonner";
  import * as AlertDialog from "#lib/components/ui/alert-dialog/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";

  type Props = {
    /** What is deleted, e.g. "Cardiology". */
    name: string;
    /** Why it can't be deleted yet, e.g. "Unpublish it first." Disables the button. */
    blocked?: string;
  };

  let { name, blocked }: Props = $props();

  let open = $state(false);
  let deleting = $state(false);

  /** The `delete` action redirects to the list on success and returns `{ error }` on failure. */
  const remove: SubmitFunction<undefined, { error: string }> = () => {
    deleting = true;
    return async ({ result, update }) => {
      if (result.type === "failure") {
        toast.error(result.data?.error ?? `"${name}" couldn't be deleted.`);
      } else {
        if (result.type === "redirect") toast.success(`"${name}" was deleted.`);
        await update();
      }
      deleting = false;
      open = false;
    };
  };
</script>

<Card.Root>
  <Card.Header>
    <Card.Title>Delete</Card.Title>
    <Card.Description>
      {blocked ?? "Removes it for good. The audit log keeps a record of what it was."}
    </Card.Description>
  </Card.Header>
  <Card.Content>
    <AlertDialog.Root bind:open>
      <AlertDialog.Trigger>
        {#snippet child({ props })}
          <Button {...props} variant="destructive" disabled={Boolean(blocked)}>Delete</Button>
        {/snippet}
      </AlertDialog.Trigger>
      <AlertDialog.Content>
        <!-- `contents` lets the dialog's grid lay out the header and footer inside the form. -->
        <form method="POST" action="?/delete" class="contents" use:enhance={remove}>
          <AlertDialog.Header>
            <AlertDialog.Title>Delete "{name}" permanently?</AlertDialog.Title>
            <AlertDialog.Description>
              This can't be undone. The audit log keeps a record that it was deleted.
            </AlertDialog.Description>
          </AlertDialog.Header>
          <AlertDialog.Footer>
            <AlertDialog.Cancel disabled={deleting}>Cancel</AlertDialog.Cancel>
            <Button type="submit" variant="destructive" disabled={deleting}>
              {#if deleting}<Spinner data-icon="inline-start" />{/if}
              Delete permanently
            </Button>
          </AlertDialog.Footer>
        </form>
      </AlertDialog.Content>
    </AlertDialog.Root>
  </Card.Content>
</Card.Root>
