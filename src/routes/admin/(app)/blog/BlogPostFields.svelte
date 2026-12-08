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
  import type { blogPostInput } from "#lib/server/modules/blog/schemas.ts";
  import type { BlogPostFormOptions } from "./options.server.ts";

  type Props = {
    form: SuperForm<InferIn<typeof blogPostInput, "zod4">, App.Superforms.Message>;
    options: BlogPostFormOptions;
  };

  let { form, options }: Props = $props();

  const formData = $derived(form.form);
</script>

<FormField {form} name="title" label="Title">
  {#snippet control(props)}
    <Input {...props} autocomplete="off" bind:value={$formData.title} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="slug"
  label="Slug"
  description={$formData.slug
    ? `The post's address: ${publicPath.blogPost($formData.slug)}. If the post was ever published, its old address redirects to the new one.`
    : "The post's address. Leave blank to make it from the title."}
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.slug} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="excerpt"
  label="Excerpt (optional)"
  description="A sentence or two for blog cards. {characterCount($formData.excerpt, 300)}"
>
  {#snippet control(props)}
    <Textarea
      {...props}
      rows={3}
      bind:value={() => $formData.excerpt ?? "", (excerpt) => ($formData.excerpt = excerpt)}
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="specialityId"
  label="Speciality (optional)"
  description="The post is listed on that speciality's page."
>
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={$formData.specialityId}
      options={options.specialities}
      emptyLabel="None"
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="reviewedById"
  label="Medically reviewed by (optional)"
  description="The doctor who checked the post for accuracy. Shown under the title."
>
  {#snippet control(props)}
    <NullableSelect
      {...props}
      bind:value={$formData.reviewedById}
      options={options.doctors}
      emptyLabel="Not reviewed"
    />
  {/snippet}
</FormField>
<FormField
  {form}
  name="coverImageId"
  label="Cover image (optional)"
  description="Shown at the top of the post and when it's shared. A wide photo works best."
>
  {#snippet control(props, labelId)}
    <ImageField {...props} {labelId} bind:value={$formData.coverImageId} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="content"
  label="Text"
  description="Needed before publishing. Start sections with Heading 2."
>
  {#snippet control(props)}
    <RichTextEditor {...props} label="Text" bind:value={$formData.content} />
  {/snippet}
</FormField>

<Field.Separator />

<SeoFields {form} />
