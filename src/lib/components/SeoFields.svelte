<script lang="ts" generics="T extends SeoFormData">
  import type { FormPath, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { characterCount, type SeoFormData } from "#lib/form-hints.ts";

  let { form }: { form: SuperForm<T, App.Superforms.Message> } = $props();

  const formData = $derived(form.form);

  // `T extends SeoFormData` guarantees these fields, but TypeScript can't work out
  // Superforms' paths for a type parameter.
  const META_TITLE = "metaTitle" as FormPath<T>;
  const META_DESCRIPTION = "metaDescription" as FormPath<T>;
</script>

<Field.Set>
  <Field.Legend>Search results</Field.Legend>
  <Field.Description>
    How the page appears on Google. Leave these blank to use the name and summary.
  </Field.Description>
  <Field.Group>
    <FormField
      {form}
      name={META_TITLE}
      label="Title (optional)"
      description={characterCount($formData.metaTitle, 70)}
    >
      {#snippet control(props)}
        <Input
          {...props}
          bind:value={() => $formData.metaTitle ?? "", (title) => ($formData.metaTitle = title)}
        />
      {/snippet}
    </FormField>
    <FormField
      {form}
      name={META_DESCRIPTION}
      label="Description (optional)"
      description={characterCount($formData.metaDescription, 160)}
    >
      {#snippet control(props)}
        <Textarea
          {...props}
          rows={3}
          bind:value={
            () => $formData.metaDescription ?? "",
            (description) => ($formData.metaDescription = description)
          }
        />
      {/snippet}
    </FormField>
  </Field.Group>
</Field.Set>
