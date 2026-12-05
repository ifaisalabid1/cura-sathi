<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import PublishStatusBadge from "#lib/components/PublishStatusBadge.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import SpecialityFields from "../SpecialityFields.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  // Keep the saved values on the form: by default Superforms resets it after a save.
  const form = adminForm(
    untrack(() => data.form),
    { dataType: "json", resetForm: false, taintedMessage: true }
  );
  const { errors, enhance, submitting, tainted } = form;
</script>

<svelte:head>
  <title>{data.speciality.name} | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/specialities")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Specialities
  </Button>
  <div class="flex flex-wrap items-center gap-2">
    <h1 class="text-2xl font-semibold">{data.speciality.name}</h1>
    <PublishStatusBadge status={data.speciality.status} />
  </div>
  <p class="text-sm text-muted-foreground">
    Last changed {formatDateTime(data.speciality.updatedAt)}.
  </p>
</div>

<Card.Root class="max-w-3xl">
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        <FormErrors errors={$errors._errors} />
        <SpecialityFields {form} />
        <div class="flex items-center gap-2">
          <Button type="submit" disabled={$submitting}>
            {#if $submitting}<Spinner data-icon="inline-start" />{/if}
            Save changes
          </Button>
          {#if $tainted}
            <span class="text-sm text-muted-foreground">You have unsaved changes.</span>
          {/if}
        </div>
      </Field.Group>
    </form>
  </Card.Content>
</Card.Root>
