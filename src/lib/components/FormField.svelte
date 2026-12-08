<script lang="ts" generics="T extends Record<string, unknown>, U extends FormPath<T>">
  import type { Snippet } from "svelte";
  import { Control, Description, Field, FieldErrors, Label, type ControlAttrs } from "formsnap";
  import type { FormPath, SuperForm } from "sveltekit-superforms";
  import * as FieldUI from "#lib/components/ui/field/index.ts";

  type Props = {
    form: SuperForm<T>;
    name: U;
    label: string;
    description?: string;
    /** `horizontal` puts the control before its label, as checkboxes are laid out. */
    orientation?: "vertical" | "horizontal";
    /**
     * The input. Spread `props` onto it: they link it to its label, hint and errors.
     * `labelId` is for controls that name themselves with the label, e.g. "Change Logo".
     */
    control: Snippet<[props: ControlAttrs, labelId: string]>;
  };

  let { form, name, label, description, orientation = "vertical", control }: Props = $props();

  const uid = $props.id();
  const labelId = `${uid}-label`;
</script>

<!-- Formsnap wires up ids and ARIA attributes; shadcn's Field components do the styling. -->
<Field {form} {name}>
  {#snippet children({ errors })}
    <FieldUI.Field {orientation} data-invalid={errors.length > 0 || undefined}>
      <!-- Control renders no element: it links the label, hint and errors to the input. -->
      <Control>
        {#snippet children({ props })}
          {#if orientation === "horizontal"}
            {@render control(props, labelId)}
            <!-- One column beside the control, so the hint and errors line up under the label. -->
            <FieldUI.Content>
              {@render fieldLabel()}
              {@render hints()}
            </FieldUI.Content>
          {:else}
            {@render fieldLabel()}
            {@render control(props, labelId)}
            {@render hints()}
          {/if}
        {/snippet}
      </Control>
    </FieldUI.Field>
  {/snippet}
</Field>

{#snippet fieldLabel()}
  <Label id={labelId}>
    l>
    {#snippet child({ props })}
      <FieldUI.Label {...props}>{label}</FieldUI.Label>
    {/snippet}
  </Label>
{/snippet}

{#snippet hints()}
  {#if description}
    <Description>
      {#snippet child({ props })}
        <FieldUI.Description {...props}>{description}</FieldUI.Description>
      {/snippet}
    </Description>
  {/if}
  <FieldErrors class="text-sm text-destructive empty:hidden" />
{/snippet}
