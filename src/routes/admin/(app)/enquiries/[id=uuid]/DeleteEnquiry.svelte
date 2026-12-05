<script lang="ts">
  import { enhance } from "$app/forms";
  import { toast } from "svelte-sonner";
  import * as AlertDialog from "#lib/components/ui/alert-dialog/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";

  let { caseNumber }: { caseNumber: string } = $props();

  let open = $state(false);
  let deleting = $state(false);
</script>

<AlertDialog.Root bind:open>
  <AlertDialog.Trigger>
    {#snippet child({ props })}
      <Button {...props} variant="destructive">Delete enquiry</Button>
    {/snippet}
  </AlertDialog.Trigger>
  <AlertDialog.Content>
    <!-- `contents` lets the dialog's grid lay out the header and footer inside the form. -->
    <form
      method="POST"
      action="?/delete"
      class="contents"
      use:enhance={() => {
        deleting = true;
        return async ({ result, update }) => {
          if (result.type === "redirect") toast.success(`${caseNumber} was deleted.`);
          await update();
          deleting = false;
          open = false;
        };
      }}
    >
      <AlertDialog.Header>
        <AlertDialog.Title>Delete {caseNumber} permanently?</AlertDialog.Title>
        <AlertDialog.Description>
          The patient's details, notes and medical reports are erased, and this can't be undone. The
          audit log keeps a record that the case was deleted, without the patient's details.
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
