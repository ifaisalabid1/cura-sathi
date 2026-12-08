<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { toast } from "svelte-sonner";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { ROLE_DESCRIPTIONS, ROLE_LABELS, STAFF_ROLES } from "#lib/permissions.ts";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const form = adminForm(
    untrack(() => data.form),
    {
      // The edit page has its own form: a different id keeps the two apart while one
      // page replaces the other.
      id: "invite-staff",
      dataType: "json",
      taintedMessage: true,
      onResult({ result }) {
        if (result.type === "redirect") {
          toast.success("Invitation sent. The link in it works for 1 hour.");
        }
      }
    }
  );
  const { form: formData, errors, enhance, submitting } = form;
</script>

<svelte:head>
  <title>Invite someone | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/staff")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Staff
  </Button>
  <h1 class="text-2xl font-semibold">Invite someone</h1>
  <p class="text-sm text-muted-foreground">
    They get an email to choose a password, then set up two-factor when they first sign in.
  </p>
</div>

<Card.Root class="max-w-3xl">
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        <FormErrors errors={$errors._errors} />
        <FormField {form} name="name" label="Name">
          {#snippet control(props)}
            <Input {...props} autocomplete="off" bind:value={$formData.name} />
          {/snippet}
        </FormField>
        <FormField {form} name="email" label="Email" description="They sign in with it.">
          {#snippet control(props)}
            <Input {...props} type="email" autocomplete="off" bind:value={$formData.email} />
          {/snippet}
        </FormField>
        <FormField
          {form}
          name="role"
          label="Role"
          description={$formData.role ? ROLE_DESCRIPTIONS[$formData.role] : undefined}
        >
          {#snippet control(props)}
            <NativeSelect.Root {...props} bind:value={$formData.role} class="w-full">
              {#each STAFF_ROLES as role (role)}
                <NativeSelect.Option value={role}>{ROLE_LABELS[role]}</NativeSelect.Option>
              {/each}
            </NativeSelect.Root>
          {/snippet}
        </FormField>
        <div class="flex gap-2">
          <Button type="submit" disabled={$submitting}>
            {#if $submitting}<Spinner data-icon="inline-start" />{/if}
            Send invitation
          </Button>
          <Button variant="ghost" href={resolve("admin/staff")}>Cancel</Button>
        </div>
      </Field.Group>
    </form>
  </Card.Content>
</Card.Root>
