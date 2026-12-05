<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { adminForm } from "#lib/admin-form.ts";
  import DeleteCard from "#lib/components/DeleteCard.svelte";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import PublishCard from "#lib/components/PublishCard.svelte";
  import PublishStatusBadge from "#lib/components/PublishStatusBadge.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import { can } from "#lib/permissions.ts";
  import SpecialityFields from "../SpecialityFields.svelte";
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

<div class="grid max-w-6xl items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
  <Card.Root>
    <Card.Content>
      <form method="POST" action="?/save" use:enhance>
        <Field.Group>
          <FormErrors errors={$errors._errors} />
          <SpecialityFields {form} />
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
    {#if can(data.user.role, { catalogue: ["publish"] })}
      <PublishCard
        status={data.speciality.status}
        publishedAt={data.speciality.publishedAt}
        {dirty}
      />
    {/if}
    {#if can(data.user.role, { catalogue: ["delete"] })}
      <DeleteCard
        name={data.speciality.name}
        blocked={data.speciality.status === "published"
          ? "Unpublish it before deleting it."
          : undefined}
      />
    {/if}
  </div>
</div>
