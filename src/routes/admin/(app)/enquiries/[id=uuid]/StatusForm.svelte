<script lang="ts">
  import { untrack } from "svelte";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { NEXT_STATUSES, STATUS_LABELS, type EnquiryStatus } from "#lib/enquiry-workflow.ts";
  import type { PageData } from "./$types";

  let { data, current }: { data: PageData["statusForm"]; current: EnquiryStatus } = $props();

  // Created once: the page re-creates this component when the case changes.
  const form = adminForm(untrack(() => data));
  const { form: formData, errors, enhance, submitting } = form;
</script>

<form method="POST" action="?/status" use:enhance>
  <Field.Group>
    <FormErrors errors={$errors._errors} />
    <FormField {form} name="status" label="Move to">
      {#snippet control(props)}
        <NativeSelect.Root {...props} bind:value={$formData.status} class="w-full">
          {#each NEXT_STATUSES[current] as status (status)}
            <NativeSelect.Option value={status}>{STATUS_LABELS[status]}</NativeSelect.Option>
          {/each}
        </NativeSelect.Root>
      {/snippet}
    </FormField>
    {#if $formData.status === "lost"}
      <FormField {form} name="lostReason" label="Why was it lost?">
        {#snippet control(props)}
          <Textarea {...props} rows={2} maxlength={300} bind:value={$formData.lostReason} />
        {/snippet}
      </FormField>
    {/if}
    <Button type="submit" variant="secondary" disabled={$submitting}>
      {#if $submitting}<Spinner data-icon="inline-start" />{/if}
      Change status
    </Button>
  </Field.Group>
</form>
