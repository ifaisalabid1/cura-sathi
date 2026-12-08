<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import ImageField from "#lib/components/media/ImageField.svelte";
  import NullableSelect from "#lib/components/NullableSelect.svelte";
  import SeoFields from "#lib/components/SeoFields.svelte";
  import RichTextEditor from "#lib/components/rich-text/RichTextEditor.svelte";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { characterCount } from "#lib/form-hints.ts";
  import { publicPath } from "#lib/public-paths.ts";
  import type { SelectOption } from "#lib/publishing.ts";
  import type { treatmentInput } from "#lib/server/modules/treatment/schemas.ts";

  type Props = {
    form: SuperForm<InferIn<typeof treatmentInput, "zod4">, App.Superforms.Message>;
    specialities: SelectOption[];
  };

  let { form, specialities }: Props = $props();

  const formData = $derived(form.form);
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
    ? `The page's address: ${publicPath.treatment($formData.slug)}. If the page was ever published, its old address redirects to the new one.`
    : "The page's address. Leave blank to make it from the name."}
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.slug} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="specialityId"
  label="Speciality"
  description="A published treatment needs a published speciality."
>
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={() => $formData.specialityId || null, (id) => ($formData.specialityId = id ?? "")}
      options={specialities}
      emptyLabel="Choose a speciality"
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="summary"
  label="Summary (optional)"
  description="A sentence or two for lists and cards. {characterCount($formData.summary, 300)}"
>
  {#snippet control(props)}
    <Textarea
      {...props}
      rows={3}
      bind:value={() => $formData.summary ?? "", (summary) => ($formData.summary = summary)}
    />
  {/snippet}
</FormField>
<div class="grid gap-7 sm:grid-cols-2">
  <FormField
    {form}
    name="hospitalStayDays"
    label="Days in hospital (optional)"
    description="Typical nights as an inpatient."
  >
    {#snippet control(props)}
      <Input
        {...props}
        type="number"
        min={0}
        max={90}
        class="max-w-24"
        bind:value={$formData.hospitalStayDays}
      />
    {/snippet}
  </FormField>
  <FormField
    {form}
    name="totalStayDays"
    label="Days in India (optional)"
    description="The whole trip, including recovery."
  >
    {#snippet control(props)}
      <Input
        {...props}
        type="number"
        min={1}
        max={180}
        class="max-w-24"
        bind:value={$formData.totalStayDays}
      />
    {/snippet}
  </FormField>
</div>
<FormField
  {form}
  name="imageId"
  label="Image (optional)"
  description="Shown on cards and at the top of its page. A wide photo works best."
>
  {#snippet control(props, labelId)}
    <ImageField {...props} {labelId} bind:value={$formData.imageId} />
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

<Field.Separator />

<SeoFields {form} />
