<script lang="ts">
  import { untrack } from "svelte";
  import { REGEXP_ONLY_DIGITS } from "bits-ui";
  import type { ControlAttrs } from "formsnap";
  import type { SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import * as InputOTP from "#lib/components/ui/input-otp/index.ts";

  let { form }: { form: SuperForm<{ code: string }> } = $props();

  // The parent passes the same form for the life of this component, so read its store once.
  const formData = untrack(() => form.form);
</script>

<FormField {form} name="code" label="Code from your authenticator app">
  {#snippet control(props: ControlAttrs)}
    <!-- `id` belongs on the real <input>, which bits-ui calls `inputId`, so the label targets it. -->
    {@const { id, ...inputProps } = props}
    <InputOTP.Root
      {...inputProps}
      inputId={id}
      maxlength={6}
      pattern={REGEXP_ONLY_DIGITS}
      autocomplete="one-time-code"
      inputmode="numeric"
      bind:value={$formData.code}
      onComplete={() => form.submit()}
    >
      {#snippet children({ cells })}
        <InputOTP.Group>
          {#each cells as cell (cell)}
            <InputOTP.Slot {cell} />
          {/each}
        </InputOTP.Group>
      {/snippet}
    </InputOTP.Root>
  {/snippet}
</FormField>
