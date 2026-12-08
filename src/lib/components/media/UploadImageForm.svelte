<script lang="ts">
  import { fileProxy, type InferIn, type SuperForm } from "sveltekit-superforms";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { IMAGE_ACCEPT, type uploadImageInput } from "#lib/media-library.ts";

  type Props = {
    form: SuperForm<InferIn<typeof uploadImageInput, "zod4">, App.Superforms.Message>;
    /** The form action that stores the image, e.g. `?/upload`. */
    action: string;
  };

  let { form, action }: Props = $props();

  const { form: formData, errors, enhance, submitting } = $derived(form);
  const file = $derived(fileProxy(form, "file"));
</script>

<form method="POST" {action} enctype="multipart/form-data" use:enhance>
  <Field.Group>
    <FormErrors errors={$errors._errors} />
    <FormField
      {form}
      name="file"
      label="Image"
      description="JPEG, PNG, WebP or AVIF, up to 10 MB. Wide photos work best for covers."
    >
      {#snippet control(props)}
        <Input {...props} type="file" accept={IMAGE_ACCEPT} bind:files={$file} />
      {/snippet}
    </FormField>
    <FormField
      {form}
      name="alt"
      label="Alt text"
      description="What the image shows, for people who can't see it and for search engines."
    >
      {#snippet control(props)}
        <Input {...props} autocomplete="off" bind:value={$formData.alt} />
      {/snippet}
    </FormField>
    <Button type="submit" disabled={$submitting}>
      {#if $submitting}<Spinner data-icon="inline-start" />{/if}
      Upload
    </Button>
  </Field.Group>
</form>
