<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { adminForm } from "#lib/admin-form.ts";
  import DeleteCard from "#lib/components/DeleteCard.svelte";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import RedirectFields from "../RedirectFields.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  // Keep the saved values on the form: by default Superforms resets it after a save.
  const form = adminForm(
    untrack(() => data.form),
    { dataType: "json", resetForm: false, taintedMessage: true }
  );
  const { errors, enhance, submitting, tainted, isTainted } = form;

  const dirty = $derived(isTainted($tainted));
</script>

<svelte:head>
  <title>Redirect from {data.redirect.fromPath} | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/redirects")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Redirects
  </Button>
  <h1 class="text-2xl font-semibold break-all">{data.redirect.fromPath}</h1>
  <p class="text-sm text-muted-foreground">
    Added {formatDateTime(data.redirect.createdAt)}. Last changed
    {formatDateTime(data.redirect.updatedAt)}.
  </p>
</div>

<div class="grid max-w-6xl items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
  <Card.Root>
    <Card.Content>
      <form method="POST" action="?/save" use:enhance>
        <Field.Group>
          <FormErrors errors={$errors._errors} />
          <RedirectFields {form} />
          <div class="flex items-center gap-2">
            <Button type="submit" disabled={$submitting}>
              {#if $submitting}<Spinner data-icon="inline-start" />{/if}
              Save changes
            </Button>
            {#if dirty}
              <span class="text-sm text-muted-foreground">You have unsaved changes.</span>
            {/if}
          </div>
        </Field.Group>
      </form>
    </Card.Content>
  </Card.Root>

  <div class="flex flex-col gap-4 lg:sticky lg:top-4">
    <Card.Root>
      <Card.Header>
        <Card.Title>Visits</Card.Title>
        <Card.Description>
          {#if data.redirect.hits > 0}
            Used {data.redirect.hits}
            {data.redirect.hits === 1 ? "time" : "times"}, last on
            {formatDateTime(data.redirect.lastHitAt!)}.
          {:else}
            Not used yet.
          {/if}
        </Card.Description>
      </Card.Header>
    </Card.Root>
    <DeleteCard name={data.redirect.fromPath} />
  </div>
</div>
