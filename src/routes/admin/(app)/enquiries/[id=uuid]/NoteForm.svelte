<script lang="ts">
  import { untrack } from "svelte";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import type { PageData } from "./$types";

  let { data }: { data: PageData["noteForm"] } = $props();

  // The form clears itself after a note is added.
  const form = adminForm(untrack(() => data));
  const { form: formData, errors, enhance, submitting } = form;
</script>

<form method="POST" action="?/note" use:enhance>
  <Field.Group>
    <FormErrors errors={$errors._errors} />
    <FormField {form} name="body" label="Add a note">
      {#snippet control(props)}
        <Textarea
          {...props}
          rows={3}
          maxlength={5000}
          placeholder="What happened, what's next"
          bind:value={$formData.body}
        />
      {/snippet}
    </FormField>
    <Button type="submit" variant="secondary" disabled={$submitting} class="self-start">
      {#if $submitting}<Spinner data-icon="inline-start" />{/if}
      Add note
    </Button>
  </Field.Group>
</form>
