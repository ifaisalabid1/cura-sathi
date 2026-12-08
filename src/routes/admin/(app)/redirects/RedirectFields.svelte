<script lang="ts">
  import type { InferIn, SuperForm } from "sveltekit-superforms";
  import FormField from "#lib/components/FormField.svelte";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import type { redirectInput } from "#lib/server/modules/redirect/schemas.ts";

  type Props = {
    form: SuperForm<InferIn<typeof redirectInput, "zod4">, App.Superforms.Message>;
  };

  let { form }: Props = $props();

  const formData = $derived(form.form);

  /** 307 and 308 also keep a form's POST a POST; pages only need 301 or 302. */
  const REDIRECT_TYPES = [
    { code: 301, label: "Permanent (301)" },
    { code: 302, label: "Temporary (302)" },
    { code: 308, label: "Permanent, for forms too (308)" },
    { code: 307, label: "Temporary, for forms too (307)" }
  ] as const;

  function setStatusCode(value: string) {
    $formData.statusCode = REDIRECT_TYPES.find(({ code }) => String(code) === value)?.code ?? 301;
  }
</script>

<FormField
  {form}
  name="fromPath"
  label="Old address"
  description="The path after the domain, e.g. /old-hospital-page. It only takes effect when no page lives there."
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.fromPath} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="toPath"
  label="New address"
  description="A path on this site, e.g. /hospitals/apollo-delhi, or a full https:// address."
>
  {#snippet control(props)}
    <Input {...props} autocomplete="off" spellcheck={false} bind:value={$formData.toPath} />
  {/snippet}
</FormField>
<FormField
  {form}
  name="statusCode"
  label="Type"
  description="Permanent passes the old address's search ranking to the new one."
>
  {#snippet control(props)}
    <!-- A select holds text, so the code is turned into a string and back. -->
    <NativeSelect.Root
      {...props}
      bind:value={() => String($formData.statusCode ?? 301), setStatusCode}
      class="w-full"
    >
      {#each REDIRECT_TYPES as type (type.code)}
        <NativeSelect.Option value={String(type.code)}>{type.label}</NativeSelect.Option>
      {/each}
    </NativeSelect.Root>
  {/snippet}
</FormField>
