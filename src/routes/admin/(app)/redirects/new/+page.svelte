<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { toast } from "svelte-sonner";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import RedirectFields from "../RedirectFields.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const form = adminForm(
    untrack(() => data.form),
    {
      // The edit page uses the same schema: a different id keeps the two forms apart while
      // one page replaces the other.
      id: "new-redirect",
      dataType: "json",
      taintedMessage: true,
      onResult({ result }) {
        if (result.type === "redirect") toast.success("Redirect added. It works straight away.");
      }
    }
  );
  const { errors, enhance, submitting } = form;
</script>

<svelte:head>
  <title>Add a redirect | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/redirects")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Redirects
  </Button>
  <h1 class="text-2xl font-semibold">Add a redirect</h1>
  <p class="text-sm text-muted-foreground">
    Visitors and search engines asking for the old address are sent to the new one.
  </p>
</div>

<Card.Root class="max-w-3xl">
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        <FormErrors errors={$errors._errors} />
        <RedirectFields {form} />
        <div class="flex gap-2">
          <Button type="submit" disabled={$submitting}>
            {#if $submitting}<Spinner data-icon="inline-start" />{/if}
            Add redirect
          </Button>
          <Button variant="ghost" href={resolve("admin/redirects")}>Cancel</Button>
        </div>
      </Field.Group>
    </form>
  </Card.Content>
</Card.Root>
