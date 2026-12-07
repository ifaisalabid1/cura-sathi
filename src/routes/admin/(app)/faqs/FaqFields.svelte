<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { characterCount } from "#lib/form-hints.ts";
  import type { faqInput } from "#lib/server/modules/faq/schemas.ts";
  import type { FaqFormOptions } from "./options.server.ts";

  type Props = {
    form: SuperForm<InferIn<typeof faqInput, "zod4">, App.Superforms.Message>;
    options: FaqFormOptions;
  };

  let { form, options }: Props = $props();

  const formData = $derived(form.form);

  const groups = $derived([
    { kind: "speciality", label: "Specialities", options: options.specialities },
    { kind: "treatment", label: "Treatments", options: options.treatments },
    { kind: "hospital", label: "Hospitals", options: options.hospitals }
  ]);

  /**
   * A question belongs to one page at most, so one select stands in for the three ids:
   * its value is e.g. "treatment:<id>", or "" for the general FAQ page.
   */
  function getPage(): string {
    const { specialityId, treatmentId, hospitalId } = $formData;
    if (specialityId) return `speciality:${specialityId}`;
    if (treatmentId) return `treatment:${treatmentId}`;
    if (hospitalId) return `hospital:${hospitalId}`;
    return "";
  }

  function setPage(value: string) {
    const [kind, id = null] = value.split(":");
    $formData.specialityId = kind === "speciality" ? id : null;
    $formData.treatmentId = kind === "treatment" ? id : null;
    $formData.hospitalId = kind === "hospital" ? id : null;
  }
</script>

<FormField {form} name="question" label="Question">
  {#snippet control(props)}
    <Input {...props} autocomplete="off" bind:value={$formData.question} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="answer"
  label="Answer"
  description="Plain text. Search engines may show it with the page. {characterCount(
    $formData.answer,
    2000
  )}"
>
  {#snippet control(props)}
    <Textarea {...props} rows={6} bind:value={$formData.answer} />
  {/snippet}
</FormField>
<!-- Errors about the page are reported on `treatmentId`, so the select uses that name. -->
<FormField
  {form}
  name="treatmentId"
  label="Shown on"
  description="The page whose questions it joins. It shows there once both are published."
>
  {#snippet control(props)}
    <NativeSelect.Root {...props} bind:value={getPage, setPage} class="w-full">
      <NativeSelect.Option value="">The general FAQ page</NativeSelect.Option>
      {#each groups as group (group.kind)}
        {#if group.options.length > 0}
          <NativeSelect.OptGroup label={group.label}>
            {#each group.options as option (option.value)}
              <NativeSelect.Option value="{group.kind}:{option.value}">
                {option.label}
              </NativeSelect.Option>
            {/each}
          </NativeSelect.OptGroup>
        {/if}
      {/each}
    </NativeSelect.Root>
  {/snippet}
</FormField>
<FormField
  {form}
  name="sortOrder"
  label="Order"
  description="Lower numbers come first on the page. Equal numbers are listed oldest first."
>
  {#snippet control(props)}
    <Input
      {...props}
      type="number"
      min={0}
      max={999}
      class="max-w-24"
      bind:value={$formData.sortOrder}
    />
  {/snippet}
</FormField>
