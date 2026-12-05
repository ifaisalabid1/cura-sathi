<script lang="ts">
  import { resolve } from "$app/paths";
  import { defaults, setMessage, superForm } from "sveltekit-superforms";
  import { zod4, zod4Client } from "sveltekit-superforms/adapters";
  import { authClient, authErrorMessage } from "#lib/auth-client.ts";
  import FormField from "#lib/components/FormField.svelte";
  import * as Alert from "#lib/components/ui/alert/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { requestPasswordResetSchema } from "../schemas.ts";

  const form = superForm(defaults(zod4(requestPasswordResetSchema)), {
    SPA: true,
    validators: zod4Client(requestPasswordResetSchema),
    async onUpdate({ form }) {
      if (!form.valid) return;

      const { error } = await authClient.requestPasswordReset({
        email: form.data.email,
        // The emailed link checks the token, then opens this page with `?token=…`.
        redirectTo: resolve("admin/password-reset/new")
      });
      if (error) {
        setMessage(form, { type: "error", text: authErrorMessage(error) });
        return;
      }

      // The same answer whether or not the account exists, so this can't reveal staff emails.
      setMessage(form, {
        type: "success",
        text: `If ${form.data.email} belongs to a staff account, we've sent it a link to choose a new password. The link works for 1 hour.`
      });
    }
  });

  const { form: formData, enhance, message, submitting } = form;
</script>

<svelte:head>
  <title>Reset your password | Bondhu Care admin</title>
</svelte:head>

<Card.Root>
  <Card.Header>
    <Card.Title>Reset your password</Card.Title>
    <Card.Description>We'll email you a link to choose a new password.</Card.Description>
  </Card.Header>
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        {#if $message}
          <Alert.Root variant={$message.type === "error" ? "destructive" : "default"}>
            <Alert.Description>{$message.text}</Alert.Description>
          </Alert.Root>
        {/if}
        <FormField {form} name="email" label="Email">
          {#snippet control(props)}
            <Input {...props} type="email" autocomplete="username" bind:value={$formData.email} />
          {/snippet}
        </FormField>
        <Button type="submit" disabled={$submitting}>
          {#if $submitting}<Spinner data-icon="inline-start" />{/if}
          Email me a link
        </Button>
      </Field.Group>
    </form>
  </Card.Content>
  <Card.Footer>
    <Button variant="link" class="w-full" href={resolve("admin/login")}>Back to sign in</Button>
  </Card.Footer>
</Card.Root>
