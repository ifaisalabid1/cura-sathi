<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import ChecklistField from "#lib/components/ChecklistField.svelte";
  import FormField from "#lib/components/FormField.svelte";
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
  import type { doctorInput } from "#lib/server/modules/doctor/schemas.ts";
  import type { DoctorFormOptions } from "./options.server.ts";

  type Props = {
    form: SuperForm<InferIn<typeof doctorInput, "zod4">, App.Superforms.Message>;
    options: DoctorFormOptions;
  };

  let { form, options }: Props = $props();

  const formData = $derived(form.form);

  /** The main hospital is chosen from the hospitals ticked above. */
  const mainHospitalOptions = $derived(
    options.hospitals.filter(({ value }) => $formData.hospitalIds?.includes(value))
  );

  /**
   * The main hospital must be one of the doctor's hospitals: keep it while it's still
   * ticked, otherwise use the first ticked one, or none.
   */
  function setHospitals(ids: string[] | undefined) {
    $formData.hospitalIds = ids;
    const main = $formData.primaryHospitalId;
    if (!ids?.length) $formData.primaryHospitalId = null;
    else if (!main || !ids.includes(main)) $formData.primaryHospitalId = ids[0];
  }
</script>

<FormField {form} name="name" label="Name" description="With the title, e.g. Dr. Asha Rao.">
  {#snippet control(props)}
    <Input {...props} autocomplete="off" bind:value={$formData.name} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="slug"
  label="Slug"
  description={$formData.slug
    ? `The page's address: ${publicPath.doctor($formData.slug)}. If the page was ever published, its old address redirects to the new one.`
    : "The page's address. Leave blank to make it from the name."}
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.slug} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="designation"
  label="Designation (optional)"
  description="e.g. Senior Consultant, Orthopaedics."
>
  {#snippet control(props)}
    <Input
      {...props}
      bind:value={
        () => $formData.designation ?? "", (designation) => ($formData.designation = designation)
      }
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="qualifications"
  label="Qualifications (optional)"
  description="e.g. MBBS, MS (Ortho), FRCS."
>
  {#snippet control(props)}
    <Input
      {...props}
      bind:value={
        () => $formData.qualifications ?? "",
        (qualifications) => ($formData.qualifications = qualifications)
      }
    />
  {/snippet}
</FormField>
<FormField {form} name="experienceYears" label="Years of experience (optional)">
  {#snippet control(props)}
    <Input
      {...props}
      type="number"
      min={0}
      max={70}
      class="max-w-24"
      bind:value={$formData.experienceYears}
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="languages"
  label="Languages (optional)"
  description="The languages they can talk to patients in. Type one and press Enter."
>
  {#snippet control(props)}
    <LabelListInput
      {...props}
      bind:value={$formData.languages}
      suggestions={options.languages}
      maxItems={15}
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
  options={options.specialities}
  bind:value={$formData.specialityIds}
/>
<ChecklistField
  {form}
  name="hospitalIds"
  legend="Hospitals (optional)"
  description="Where they see patients."
  options={options.hospitals}
  bind:value={() => $formData.hospitalIds, setHospitals}
/>
<FormField
  {form}
  name="primaryHospitalId"
  label="Main hospital"
  description="Shown with their name, and where enquiries for them go. A published profile needs a published main hospital."
>
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={$formData.primaryHospitalId}
      options={mainHospitalOptions}
      emptyLabel={mainHospitalOptions.length > 0
        ? "Choose a hospital"
        : "Tick their hospitals first"}
      disabled={mainHospitalOptions.length === 0}
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="photoId"
  label="Photo (optional)"
  description="A portrait with the face in the middle: it's shown cropped to a square or circle."
>
  {#snippet control(props, labelId)}
    <ImageField {...props} {labelId} bind:value={$formData.photoId} />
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
  description="Their biography: training, experience and special interests. Start sections with Heading 2."
>
  {#snippet control(props)}
    <RichTextEditor {...props} label="Page content" bind:value={$formData.content} />
  {/snippet}
</FormField>

<Field.Separator />

<SeoFields {form} />
