<script lang="ts">
  import { goto } from "$app/navigation";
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
  import { loginSchema } from "../schemas.ts";

  const form = superForm(defaults(zod4(loginSchema)), {
    // Submitted from the browser to better-auth, not to a form action: see `authClient`.
    SPA: true,
    validators: zod4Client(loginSchema),
    // A refused sign-in should keep the email: superforms clears every field by default.
    resetForm: false,
    async onUpdate({ form }) {
      if (!form.valid) return;

      const { data, error } = await authClient.signIn.email(form.data);
      if (error) {
        form.data.password = "";
        setMessage(form, { type: "error", text: authErrorMessage(error) });
        return;
      }

      const redirectTo = safeRedirectTo(page.url.searchParams.get("redirectTo"));
      if ("twoFactorRedirect" in data) {
        await goto(resolve(`admin/login/two-factor?redirectTo=${encodeURIComponent(redirectTo)}`));
      } else {
        // Not enrolled in 2FA yet: the admin guard will send them to set it up.
        window.location.assign(redirectTo);
      }
    }
  });

  const { form: formData, enhance, message, submitting } = form;
</script>

<svelte:head>
  <title>Sign in | Bondhu Care admin</title>
</svelte:head>

<Card.Root>
  <Card.Header>
    <Card.Title>Sign in</Card.Title>
    <Card.Description>For Bondhu Care staff.</Card.Description>
  </Card.Header>
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        {#if $message}
          <Alert.Root variant="destructive">
            <Alert.Description>{$message.text}</Alert.Description>
          </Alert.Root>
        {/if}
        <FormField {form} name="email" label="Email">
          {#snippet control(props)}
            <Input {...props} type="email" autocomplete="username" bind:value={$formData.email} />
          {/snippet}
        </FormField>
        <FormField {form} name="password" label="Password">
          {#snippet control(props)}
            <Input
              {...props}
              type="password"
              autocomplete="current-password"
              bind:value={$formData.password}
            />
          {/snippet}
        </FormField>
        <Button type="submit" disabled={$submitting}>
          {#if $submitting}<Spinner data-icon="inline-start" />{/if}
          Sign in
        </Button>
      </Field.Group>
    </form>
  </Card.Content>
  <Card.Footer>
    <Button variant="link" class="w-full" href={resolve("admin/password-reset")}>
      Forgot your password?
    </Button>
  </Card.Footer>
</Card.Root>
