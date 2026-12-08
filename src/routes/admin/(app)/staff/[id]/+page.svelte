<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import { ROLE_DESCRIPTIONS, ROLE_LABELS, STAFF_ROLES } from "#lib/permissions.ts";
  import StaffStatusBadge from "../StaffStatusBadge.svelte";
  import ActionButton from "./ActionButton.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  // Keep the saved values on the form: by default Superforms resets it after a save.
  const form = adminForm(
    untrack(() => data.form),
    { dataType: "json", resetForm: false, taintedMessage: true }
  );
  const { form: formData, errors, enhance, submitting, tainted, isTainted } = form;

  const dirty = $derived(isTainted($tainted));
  const account = $derived(data.account);
</script>

<svelte:head>
  <title>{account.name} | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/staff")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Staff
  </Button>
  <h1 class="flex flex-wrap items-center gap-2 text-2xl font-semibold">
    {account.name}
    <StaffStatusBadge banned={account.banned} hasPassword={account.hasPassword} />
  </h1>
  <p class="text-sm text-muted-foreground">
    {account.email}. Added {formatDateTime(account.createdAt)}.
  </p>
</div>

<div class="grid max-w-6xl items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
  <Card.Root>
    <Card.Content>
      <form method="POST" action="?/save" use:enhance>
        <Field.Group>
          <FormErrors errors={$errors._errors} />
          <FormField {form} name="name" label="Name">
            {#snippet control(props)}
              <Input {...props} autocomplete="off" bind:value={$formData.name} />
            {/snippet}
          </FormField>
          <FormField
            {form}
            name="role"
            label="Role"
            description={data.self
              ? "You can't change your own role. Ask another admin."
              : $formData.role && ROLE_DESCRIPTIONS[$formData.role]}
          >
            {#snippet control(props)}
              <NativeSelect.Root
                {...props}
                bind:value={$formData.role}
                disabled={data.self}
                class="w-full"
              >
                {#each STAFF_ROLES as role (role)}
                  <NativeSelect.Option value={role}>{ROLE_LABELS[role]}</NativeSelect.Option>
                {/each}
              </NativeSelect.Root>
            {/snippet}
          </FormField>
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
        <Card.Title>Signing in</Card.Title>
        <Card.Description>
          {#if !account.hasPassword}
            Invited: they haven't chosen a password yet.
          {:else if account.twoFactorEnabled}
            Password and two-factor are set up.
          {:else}
            They have a password, and set up two-factor the next time they sign in.
          {/if}
        </Card.Description>
      </Card.Header>
      {#if !data.self && !account.banned}
        <Card.Content>
          {#if !account.hasPassword}
            <ActionButton
              action="resendInvitation"
              label="Resend invitation"
              done="Invitation sent again. The link in it works for 1 hour."
            />
          {/if}
          {#if account.twoFactorEnabled}
            <ActionButton
              action="resetTwoFactor"
              label="Reset two-factor"
              done="Two-factor reset. They set it up again the next time they sign in."
              confirm={{
                title: `Reset two-factor for ${account.name}?`,
                description:
                  "For a lost or replaced phone. They're signed out now, then sign in with their password and set up two-factor again. Check it's really them asking first."
              }}
            />
          {/if}
        </Card.Content>
      {/if}
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>Access</Card.Title>
        <Card.Description>
          {#if data.self}
            This is your account. Another admin can change your role or access.
          {:else if account.banned}
            Deactivated: they can't sign in. Their name stays on their past work.
          {:else}
            They can sign in. Deactivate the account when they leave.
          {/if}
        </Card.Description>
      </Card.Header>
      {#if !data.self}
        <Card.Content>
          {#if account.banned}
            <ActionButton action="reactivate" label="Reactivate" done="They can sign in again." />
          {:else}
            <ActionButton
              action="deactivate"
              label="Deactivate"
              variant="destructive"
              done="Deactivated. They've been signed out."
              confirm={{
                title: `Deactivate ${account.name}?`,
                description:
                  "They're signed out everywhere and can't sign in again until an admin reactivates them. Reassign their open enquiries."
              }}
            />
          {/if}
        </Card.Content>
      {/if}
    </Card.Root>
  </div>
</div>
