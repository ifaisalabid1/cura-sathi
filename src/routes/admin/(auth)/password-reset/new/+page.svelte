<script lang="ts">
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import { toast } from "svelte-sonner";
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
  import { PASSWORD_MIN_LENGTH } from "#lib/password-policy.ts";
  import { newPasswordSchema } from "../../schemas.ts";

  // better-auth checks the emailed link first, then sends `?token=…`, or `?error=…` if it's dead.
  const token = $derived(
    page.url.searchParams.get("error") ? null : page.url.searchParams.get("token")
  );

  const form = superForm(defaults(zod4(newPasswordSchema)), {
    SPA: true,
    validators: zod4Client(newPasswordSchema),
    async onUpdate({ form }) {
      if (!form.valid || !token) return;

      const { error } = await authClient.resetPassword({ newPassword: form.data.password, token });
      if (error) {
        setMessage(form, { type: "error", text: authErrorMessage(error) });
        return;
      }

      // Every session was signed out, this one included: start again with the new password.
      toast.success("Password changed. Sign in with your new password.");
      await goto(resolve("admin/login"));
    }
  });

  const { form: formData, enhance, message, submitting } = form;
</script>

<svelte:head>
  <title>Choose a new password | Bondhu Care admin</title>
</svelte:head>

<Card.Root>
  {#if token}
    <Card.Header>
      <Card.Title>Choose a new password</Card.Title>
      <Card.Description>
        Use at least {PASSWORD_MIN_LENGTH} characters. A few unrelated words make a strong password that's
        easy to type. You'll be signed out everywhere.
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
          <FormField {form} name="password" label="New password">
            {#snippet control(props)}
              <Input
                {...props}
                type="password"
                autocomplete="new-password"
                bind:value={$formData.password}
              />
            {/snippet}
          </FormField>
          <FormField {form} name="confirmPassword" label="Type it again">
            {#snippet control(props)}
              <Input
                {...props}
                type="password"
                autocomplete="new-password"
                bind:value={$formData.confirmPassword}
              />
            {/snippet}
          </FormField>
          <Button type="submit" disabled={$submitting}>
            {#if $submitting}<Spinner data-icon="inline-start" />{/if}
            Change password
          </Button>
        </Field.Group>
      </form>
    </Card.Content>
  {:else}
    <Card.Header>
      <Card.Title>This link doesn't work</Card.Title>
      <Card.Description>
        It has expired or has already been used. Reset links work once, for 1 hour.
      </Card.Description>
    </Card.Header>
    <Card.Footer>
      <Button class="w-full" href={resolve("admin/password-reset")}>Send a new link</Button>
    </Card.Footer>
  {/if}
</Card.Root>
