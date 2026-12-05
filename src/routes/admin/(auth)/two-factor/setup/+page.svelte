<script lang="ts">
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { toast } from "svelte-sonner";
  import { defaults, setMessage, superForm } from "sveltekit-superforms";
  import { zod4, zod4Client } from "sveltekit-superforms/adapters";
  import { authClient, authErrorMessage } from "#lib/auth-client.ts";
  import FormField from "#lib/components/FormField.svelte";
  import QrCode from "#lib/components/QrCode.svelte";
  import * as Alert from "#lib/components/ui/alert/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { confirmPasswordSchema, twoFactorCodeSchema } from "../../schemas.ts";
  import TotpCodeField from "../../TotpCodeField.svelte";

  /** The authenticator secret (inside `totpURI`) and backup codes, shown only on this page. */
  let enrolment = $state<{ totpURI: string; backupCodes: string[] }>();
  let verified = $state(false);

  const passwordForm = superForm(defaults(zod4(confirmPasswordSchema)), {
    SPA: true,
    validators: zod4Client(confirmPasswordSchema),
    async onUpdate({ form }) {
      if (!form.valid) return;

      const { data, error } = await authClient.twoFactor.enable({
        password: form.data.password,
        method: "totp"
      });
      form.data.password = "";
      if (error) {
        setMessage(form, { type: "error", text: authErrorMessage(error) });
        return;
      }

      if (data.method === "totp") enrolment = data;
    }
  });

  // Until this code is checked, the account still signs in without 2FA.
  const codeForm = superForm(defaults(zod4(twoFactorCodeSchema)), {
    SPA: true,
    validators: zod4Client(twoFactorCodeSchema),
    async onUpdate({ form }) {
      if (!form.valid) return;

      const { error } = await authClient.twoFactor.verifyTotp({ code: form.data.code });
      if (error) {
        form.data.code = "";
        setMessage(form, { type: "error", text: authErrorMessage(error) });
        return;
      }

      verified = true;
    }
  });

  const {
    form: passwordData,
    enhance: passwordEnhance,
    message: passwordMessage,
    submitting: passwordSubmitting
  } = passwordForm;
  const { enhance: codeEnhance, message: codeMessage, submitting: codeSubmitting } = codeForm;

  /** The secret in the QR code, for typing into an app by hand, in groups of four. */
  const secret = $derived(
    enrolment && new URL(enrolment.totpURI).searchParams.get("secret")?.replace(/(.{4})/g, "$1 ")
  );

  function backupCodesText(codes: string[]): string {
    return `Bondhu Care backup codes\nEach code works once.\n\n${codes.join("\n")}\n`;
  }

  async function copyBackupCodes(codes: string[]) {
    try {
      await navigator.clipboard.writeText(backupCodesText(codes));
      toast.success("Backup codes copied.");
    } catch {
      // The browser can refuse, e.g. without permission: there are other ways to save them.
      toast.error("Couldn't copy the codes. Download them, or select and copy them instead.");
    }
  }

  function downloadBackupCodes(codes: string[]) {
    const link = document.createElement("a");
    link.href = URL.createObjectURL(new Blob([backupCodesText(codes)], { type: "text/plain" }));
    link.download = "bondhu-care-backup-codes.txt";
    link.click();
    URL.revokeObjectURL(link.href);
  }
</script>

<svelte:head>
  <title>Set up two-factor authentication | Bondhu Care admin</title>
</svelte:head>

<Card.Root>
  {#if !enrolment}
    <Card.Header>
      <Card.Title>Set up two-factor authentication</Card.Title>
      <Card.Description>
        The admin holds patient information, so every staff account needs a code from an
        authenticator app as well as a password. Confirm your password to start.
      </Card.Description>
    </Card.Header>
    <Card.Content>
      <form method="POST" use:passwordEnhance>
        <Field.Group>
          {#if $passwordMessage}
            <Alert.Root variant="destructive">
              <Alert.Description>{$passwordMessage.text}</Alert.Description>
            </Alert.Root>
          {/if}
          <FormField form={passwordForm} name="password" label="Password">
            {#snippet control(props)}
              <Input
                {...props}
                type="password"
                autocomplete="current-password"
                bind:value={$passwordData.password}
              />
            {/snippet}
          </FormField>
          <Button type="submit" disabled={$passwordSubmitting}>
            {#if $passwordSubmitting}<Spinner data-icon="inline-start" />{/if}
            Continue
          </Button>
        </Field.Group>
      </form>
    </Card.Content>
  {:else if !verified}
    <Card.Header>
      <Card.Title>Scan the QR code</Card.Title>
      <Card.Description>
        Scan it with an authenticator app such as Google Authenticator, Microsoft Authenticator or
        1Password, then enter the 6-digit code the app shows.
      </Card.Description>
    </Card.Header>
    <Card.Content>
      <form method="POST" use:codeEnhance>
        <Field.Group>
          <div class="flex flex-col items-center gap-2">
            <QrCode value={enrolment.totpURI} label="QR code for your authenticator app" />
            <p class="text-center text-sm text-muted-foreground">
              Can't scan it? Enter this key instead:<br />
              <code class="font-mono text-foreground select-all">{secret}</code>
            </p>
          </div>
          {#if $codeMessage}
            <Alert.Root variant="destructive">
              <Alert.Description>{$codeMessage.text}</Alert.Description>
            </Alert.Root>
          {/if}
          <TotpCodeField form={codeForm} />
          <Button type="submit" disabled={$codeSubmitting}>
            {#if $codeSubmitting}<Spinner data-icon="inline-start" />{/if}
            Turn on two-factor authentication
          </Button>
        </Field.Group>
      </form>
    </Card.Content>
  {:else}
    {@const codes = enrolment.backupCodes}
    <Card.Header>
      <Card.Title>Save your backup codes</Card.Title>
      <Card.Description>
        If you lose your phone, sign in with one of these codes instead. Each code works once. Keep
        them somewhere safe, such as a password manager: they won't be shown again.
      </Card.Description>
    </Card.Header>
    <Card.Content class="flex flex-col gap-4">
      <ol class="grid grid-cols-2 gap-2 rounded-md bg-muted p-4 text-center font-mono text-sm">
        {#each codes as code (code)}
          <li>{code}</li>
        {/each}
      </ol>
      <div class="grid grid-cols-2 gap-2">
        <Button variant="outline" onclick={() => copyBackupCodes(codes)}>Copy</Button>
        <Button variant="outline" onclick={() => downloadBackupCodes(codes)}>Download</Button>
      </div>
    </Card.Content>
    <Card.Footer>
      <Button class="w-full" onclick={() => goto(resolve("admin"), { refreshAll: true })}>
        I've saved my codes: continue
      </Button>
    </Card.Footer>
  {/if}
</Card.Root>
