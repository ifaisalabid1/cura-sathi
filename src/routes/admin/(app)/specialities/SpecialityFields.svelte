<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import RichTextEditor from "#lib/components/rich-text/RichTextEditor.svelte";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { publicPath } from "#lib/public-paths.ts";
  import type { specialityInput } from "#lib/server/modules/speciality/schemas.ts";

  type Props = {
    form: SuperForm<InferIn<typeof specialityInput, "zod4">, App.Superforms.Message>;
  };

  let { form }: Props = $props();

  const formData = $derived(form.form);

  /** e.g. "42 of 70 characters." */
  const count = (value: string | null | undefined, max: number) =>
    `${value?.length ?? 0} of ${max} characters.`;
</script>

<FormField {form} name="name" label="Name">
  {#snippet control(props)}
    <Input {...props} autocomplete="off" bind:value={$formData.name} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="slug"
  label="Slug"
  description={$formData.slug
    ? `The page's address: ${publicPath.speciality($formData.slug)}. If the page was ever published, its old address redirects to the new one.`
    : "The page's address. Leave blank to make it from the name."}
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.slug} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="summary"
  label="Summary (optional)"
  description="A sentence or two for lists and cards. {count($formData.summary, 300)}"
>
  {#snippet control(props)}
    <Textarea
      {...props}
      rows={3}
      bind:value={() => $formData.summary ?? "", (summary) => ($formData.summary = summary)}
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="content"
  label="Page content (optional)"
  description="The main text of the page, below its title. Start sections with Heading 2."
>
  {#snippet control(props)}
    <RichTextEditor {...props} label="Page content" bind:value={$formData.content} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="sortOrder"
  label="Order"
  description="Lower numbers are listed first. Equal numbers are listed by name."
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

<Field.Separator />

<Field.Set>
  <Field.Legend>Search results</Field.Legend>
  <Field.Description>
    How the page appears on Google. Leave these blank to use the name and summary.
  </Field.Description>
  <Field.Group>
    <FormField
      {form}
      name="metaTitle"
      label="Title (optional)"
      description={count($formData.metaTitle, 70)}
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
      name="metaDescription"
      label="Description (optional)"
      description={count($formData.metaDescription, 160)}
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
