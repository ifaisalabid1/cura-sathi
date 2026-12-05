<script lang="ts">
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import { defaults, setMessage, superForm } from "sveltekit-superforms";
  import { zod4, zod4Client } from "sveltekit-superforms/adapters";
  import { safeRedirectTo } from "#lib/admin-paths.ts";
  import { authClient, authErrorMessage } from "#lib/auth-client.ts";
  import FormField from "#lib/components/FormField.svelte";
  import * as Alert from "#lib/components/ui/alert/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { twoFactorCodeSchema } from "../../schemas.ts";
  import TotpCodeField from "../../TotpCodeField.svelte";

  let useBackupCode = $state(false);

  const form = superForm(defaults(zod4(twoFactorCodeSchema)), {
    SPA: true,
    validators: zod4Client(twoFactorCodeSchema),
    async onUpdate({ form }) {
      if (!form.valid) return;

      const { code } = form.data;
      const { error } = useBackupCode
        ? await authClient.twoFactor.verifyBackupCode({ code })
        : await authClient.twoFactor.verifyTotp({ code });

      if (error) {
        form.data.code = "";
        setMessage(form, { type: "error", text: authErrorMessage(error) });
        return;
      }

      // A full page load, not `goto()`: it accepts any admin path, even one from an old
      // bookmark that no longer matches a route, and starts the app afresh as the new user.
      window.location.assign(safeRedirectTo(page.url.searchParams.get("redirectTo")));
    }
  });

  const { form: formData, enhance, message, submitting } = form;

  function toggleBackupCode() {
    useBackupCode = !useBackupCode;
    form.reset();
  }
</script>

<svelte:head>
  <title>Two-factor authentication | Bondhu Care admin</title>
</svelte:head>

<Card.Root>
  <Card.Header>
    <Card.Title>Two-factor authentication</Card.Title>
    <Card.Description>
      {useBackupCode
        ? "Enter one of the backup codes you saved when you set up two-factor authentication."
        : "Enter the code your authenticator app shows for Bondhu Care."}
    </Card.Description>
  </Card.Header>
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        {#if $message}
          <Alert.Root variant="destructive">
            <Alert.Description>{$message.text}</Alert.Description>
          </Alert.Root>
        {/if}
        {#if useBackupCode}
          <FormField {form} name="code" label="Backup code">
            {#snippet control(props)}
              <Input
                {...props}
                autocomplete="off"
                autocapitalize="off"
                spellcheck="false"
                bind:value={$formData.code}
              />
            {/snippet}
          </FormField>
        {:else}
          <TotpCodeField {form} />
        {/if}
        <Button type="submit" disabled={$submitting}>
          {#if $submitting}<Spinner data-icon="inline-start" />{/if}
          Verify
        </Button>
      </Field.Group>
    </form>
  </Card.Content>
  <Card.Footer class="flex-col">
    <Button variant="link" onclick={toggleBackupCode}>
      {useBackupCode ? "Use your authenticator app instead" : "Lost your phone? Use a backup code"}
    </Button>
    <Button variant="link" href={resolve("admin/login")}>Back to sign in</Button>
  </Card.Footer>
</Card.Root>
