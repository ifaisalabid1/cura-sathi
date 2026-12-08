<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import ImageField from "#lib/components/media/ImageField.svelte";
  import SeoFields from "#lib/components/SeoFields.svelte";
  import RichTextEditor from "#lib/components/rich-text/RichTextEditor.svelte";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { characterCount } from "#lib/form-hints.ts";
  import { publicPath } from "#lib/public-paths.ts";
  import type { cityInput } from "#lib/server/modules/city/schemas.ts";

  type Props = {
    form: SuperForm<InferIn<typeof cityInput, "zod4">, App.Superforms.Message>;
  };

  let { form }: Props = $props();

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
    ? `The page's address: ${publicPath.city($formData.slug)}. If the page was ever published, its old address redirects to the new one.`
    : "The page's address. Leave blank to make it from the name."}
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.slug} />
  {/snippet}
</FormField>
<FormField {form} name="state" label="State">
  {#snippet control(props)}
    <Input {...props} autocomplete="off" bind:value={$formData.state} />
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
  name="imageId"
  label="Image (optional)"
  description="A photo of the city, for cards and the top of its page."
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
