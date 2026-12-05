<script lang="ts">
  import { untrack } from "svelte";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import type { PageData } from "./$types";

  type Props = {
    data: PageData["assignForm"];
    handlers: PageData["handlers"];
    /** Admins can give the case to anyone; others may only take an unassigned case. */
    canAssign: boolean;
    userId: string;
  };

  let { data, handlers, canAssign, userId }: Props = $props();

  // Created once: the page re-creates this component when the case changes.
  const form = adminForm(untrack(() => data));
  const { form: formData, errors, enhance, submitting } = form;
</script>

<form method="POST" action="?/assign" use:enhance>
  <Field.Group>
    <FormErrors errors={$errors._errors} />
    {#if canAssign}
      <FormField {form} name="assigneeId" label="Assigned to">
        {#snippet control(props)}
          <!-- Unassigned is `null` in the form and "" in the select. -->
          <NativeSelect.Root
            {...props}
            bind:value={
              () => $formData.assigneeId ?? "", (id) => ($formData.assigneeId = id || null)
            }
            class="w-full"
          >
            <NativeSelect.Option value="">Unassigned</NativeSelect.Option>
            {#each handlers as handler (handler.id)}
              <NativeSelect.Option value={handler.id}>{handler.name}</NativeSelect.Option>
            {/each}
          </NativeSelect.Root>
        {/snippet}
      </FormField>
    {:else}
      <input type="hidden" name="assigneeId" value={userId} />
    {/if}
    <Button type="submit" variant="secondary" disabled={$submitting}>
      {#if $submitting}<Spinner data-icon="inline-start" />{/if}
      {canAssign ? "Save" : "Take this case"}
    </Button>
  </Field.Group>
</form>
