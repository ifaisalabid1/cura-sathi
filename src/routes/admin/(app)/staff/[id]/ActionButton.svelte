<script lang="ts">
  import { enhance, type SubmitFunction } from "$app/forms";
  import { toast } from "svelte-sonner";
  import * as AlertDialog from "#lib/components/ui/alert-dialog/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";

  type Props = {
    /** The form action it posts to, e.g. `deactivate` for `?/deactivate`. */
    action: string;
    label: string;
    /** Shown in a toast once it's done. */
    done: string;
    variant?: "outline" | "destructive";
    /** Ask first, with this question and explanation. */
    confirm?: { title: string; description: string };
  };

  let { action, label, done, variant = "outline", confirm }: Props = $props();

  let open = $state(false);
  let pending = $state(false);

  /** The actions return nothing when done and `{ error }` when refused. */
  const submit: SubmitFunction<undefined, { error: string }> = () => {
    pending = true;
    return async ({ result, update }) => {
      if (result.type === "failure") {
        toast.error(result.data?.error ?? "That didn't work. Please try again.");
      } else {
        if (result.type === "success") toast.success(done);
        await update();
      }
      pending = false;
      open = false;
    };
  };
</script>

{#if confirm}
  <AlertDialog.Root bind:open>
    <AlertDialog.Trigger>
      {#snippet child({ props })}
        <Button {...props} {variant}>{label}</Button>
      {/snippet}
    </AlertDialog.Trigger>
    <AlertDialog.Content>
      <!-- `contents` lets the dialog's grid lay out the header and footer inside the form. -->
      <form method="POST" action="?/{action}" class="contents" use:enhance={submit}>
        <AlertDialog.Header>
          <AlertDialog.Title>{confirm.title}</AlertDialog.Title>
          <AlertDialog.Description>{confirm.description}</AlertDialog.Description>
        </AlertDialog.Header>
        <AlertDialog.Footer>
          <AlertDialog.Cancel disabled={pending}>Cancel</AlertDialog.Cancel>
          <Button type="submit" {variant} disabled={pending}>
            {#if pending}<Spinner data-icon="inline-start" />{/if}
            {label}
          </Button>
        </AlertDialog.Footer>
      </form>
    </AlertDialog.Content>
  </AlertDialog.Root>
{:else}
  <!-- `contents`: the button sits in the card's column like the dialog buttons do. -->
  <form method="POST" action="?/{action}" class="contents" use:enhance={submit}>
    <Button type="submit" {variant} disabled={pending}>
      {#if pending}<Spinner data-icon="inline-start" />{/if}
      {label}
    </Button>
  </form>
{/if}
