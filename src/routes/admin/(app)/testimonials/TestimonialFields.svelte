<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import ImageField from "#lib/components/media/ImageField.svelte";
  import NullableSelect from "#lib/components/NullableSelect.svelte";
  import { Checkbox } from "#lib/components/ui/checkbox/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { characterCount } from "#lib/form-hints.ts";
  import type { testimonialInput } from "#lib/server/modules/testimonial/schemas.ts";
  import type { TestimonialFormOptions } from "./options.server.ts";

  type Props = {
    form: SuperForm<InferIn<typeof testimonialInput, "zod4">, App.Superforms.Message>;
    options: TestimonialFormOptions;
  };

  let { form, options }: Props = $props();

  const formData = $derived(form.form);

  const RATINGS = [5, 4, 3, 2, 1].map((stars) => ({
    value: String(stars),
    label: stars === 1 ? "1 star" : `${stars} stars`
  }));
</script>

<FormField
  {form}
  name="patientName"
  label="Patient's name"
  description="As they agreed to be named, e.g. Rahim U."
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" bind:value={$formData.patientName} />
  {/snippet}
</FormField>
<FormField {form} name="countryCode" label="Country (optional)">
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={$formData.countryCode}
      options={options.countries}
      emptyLabel="Not shown"
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="quote"
  label="Their story"
  description="In their words. {characterCount($formData.quote, 1500)}"
>
  {#snippet control(props)}
    <Textarea {...props} rows={6} bind:value={$formData.quote} />
  {/snippet}
</FormField>
<FormField {form} name="rating" label="Rating (optional)">
  {#snippet control(props)}
    <!-- A select holds text, so the rating is turned into a string and back. -->
    <NullableSelect
      {...props}
      bind:value={
        () => ($formData.rating == null ? null : String($formData.rating)),
        (rating) => ($formData.rating = rating ? Number(rating) : null)
      }
      options={RATINGS}
      emptyLabel="No rating"
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="photoId"
  label="Photo (optional)"
  description="Only with the patient's written consent, like the story itself."
>
  {#snippet control(props, labelId)}
    <ImageField {...props} {labelId} bind:value={$formData.photoId} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="videoUrl"
  label="Video (optional)"
  description="A YouTube link to their video story, e.g. https://youtu.be/…"
>
  {#snippet control(props)}
    <Input
      {...props}
      type="url"
      inputmode="url"
      spellcheck={false}
      bind:value={() => $formData.videoUrl ?? "", (url) => ($formData.videoUrl = url)}
    />
  {/snippet}
</FormField>
<FormField {form} name="treatmentId" label="Treatment (optional)">
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={$formData.treatmentId}
      options={options.treatments}
      emptyLabel="None"
    />
  {/snippet}
</FormField>
<FormField {form} name="hospitalId" label="Hospital (optional)">
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={$formData.hospitalId}
      options={options.hospitals}
      emptyLabel="None"
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="hasConsent"
  label="The patient agreed in writing to this being published"
  description="Needed before publishing. Keep their written consent on file."
  orientation="horizontal"
>
  {#snippet control(props)}
    <Checkbox {...props} bind:checked={$formData.hasConsent} />
  {/snippet}
</FormField>
<FormField {form} name="featured" label="Feature on the home page" orientation="horizontal">
  {#snippet control(props)}
    <Checkbox {...props} bind:checked={$formData.featured} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="sortOrder"
  label="Order"
  description="Lower numbers come first. Featured stories are listed before the rest."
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
