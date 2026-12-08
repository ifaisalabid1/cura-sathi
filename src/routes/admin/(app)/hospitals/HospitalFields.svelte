<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import ChecklistField from "#lib/components/ChecklistField.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import GalleryField from "#lib/components/media/GalleryField.svelte";
  import ImageField from "#lib/components/media/ImageField.svelte";
  import LabelListInput from "#lib/components/LabelListInput.svelte";
  import NullableSelect from "#lib/components/NullableSelect.svelte";
  import SeoFields from "#lib/components/SeoFields.svelte";
  import RichTextEditor from "#lib/components/rich-text/RichTextEditor.svelte";
  import { Checkbox } from "#lib/components/ui/checkbox/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { characterCount } from "#lib/form-hints.ts";
  import { publicPath } from "#lib/public-paths.ts";
  import type { hospitalInput } from "#lib/server/modules/hospital/schemas.ts";
  import type { HospitalFormOptions } from "./options.server.ts";

  type Props = {
    form: SuperForm<InferIn<typeof hospitalInput, "zod4">, App.Superforms.Message>;
    options: HospitalFormOptions;
  };

  let { form, options }: Props = $props();

  const formData = $derived(form.form);
  const thisYear = new Date().getFullYear();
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
    ? `The page's address: ${publicPath.hospital($formData.slug)}. If the page was ever published, its old address redirects to the new one.`
    : "The page's address. Leave blank to make it from the name."}
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.slug} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="cityId"
  label="City"
  description="A published hospital needs a published city."
>
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={() => $formData.cityId || null, (id) => ($formData.cityId = id ?? "")}
      options={options.cities}
      emptyLabel="Choose a city"
    />
  {/snippet}
</FormField>
<FormField {form} name="address" label="Address (optional)">
  {#snippet control(props)}
    <Textarea
      {...props}
      rows={2}
      bind:value={() => $formData.address ?? "", (address) => ($formData.address = address)}
    />
  {/snippet}
</FormField>
<div class="grid gap-7 sm:grid-cols-2">
  <FormField {form} name="establishedYear" label="Year established (optional)">
    {#snippet control(props)}
      <Input
        {...props}
        type="number"
        min={1800}
        max={thisYear}
        class="max-w-28"
        bind:value={$formData.establishedYear}
      />
    {/snippet}
  </FormField>
  <FormField {form} name="bedCount" label="Beds (optional)">
    {#snippet control(props)}
      <Input
        {...props}
        type="number"
        min={1}
        max={10000}
        class="max-w-28"
        bind:value={$formData.bedCount}
      />
    {/snippet}
  </FormField>
</div>
<FormField
  {form}
  name="accreditations"
  label="Accreditations (optional)"
  description="Type one and press Enter, e.g. JCI or NABH."
>
  {#snippet control(props)}
    <LabelListInput
      {...props}
      bind:value={$formData.accreditations}
      suggestions={options.accreditations}
      maxItems={10}
      maxLength={30}
    />
  {/snippet}
</FormField>
<FormField {form} name="featured" label="Feature on the home page" orientation="horizontal">
  {#snippet control(props)}
    <Checkbox {...props} bind:checked={$formData.featured} />
  {/snippet}
</FormField>
<ChecklistField
  {form}
  name="specialityIds"
  legend="Specialities (optional)"
  description="The departments it's known for."
  options={options.specialities}
  bind:value={$formData.specialityIds}
/>
<ChecklistField
  {form}
  name="treatmentIds"
  legend="Treatments (optional)"
  description="What patients can have done here. Its page lists these."
  options={options.treatments}
  bind:value={$formData.treatmentIds}
/>
<FormField
  {form}
  name="logoId"
  label="Logo (optional)"
  description="Shown small, next to its name and on cards. A square logo works best."
>
  {#snippet control(props, labelId)}
    <ImageField {...props} {labelId} bind:value={$formData.logoId} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="coverImageId"
  label="Cover image (optional)"
  description="The wide photo at the top of its page."
>
  {#snippet control(props, labelId)}
    <ImageField {...props} {labelId} bind:value={$formData.coverImageId} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="galleryImageIds"
  label="Gallery (optional)"
  description="Photos of the hospital, in the order shown. Up to 30."
>
  {#snippet control(props, labelId)}
    <GalleryField {...props} {labelId} bind:value={$formData.galleryImageIds} max={30} />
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
