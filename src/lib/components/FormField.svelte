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
    /** The input. Spread `props` onto it: they link it to its label, hint and errors. */
    control: Snippet<[ControlAttrs]>;
  };

  let { form, name, label, description, control }: Props = $props();
</script>

<!-- Formsnap wires up ids and ARIA attributes; shadcn's Field components do the styling. -->
<Field {form} {name}>
  {#snippet children({ errors })}
    <FieldUI.Field data-invalid={errors.length > 0 || undefined}>
      <Control>
        {#snippet children({ props })}
          <Label>
            {#snippet child({ props: labelProps })}
              <FieldUI.Label {...labelProps}>{label}</FieldUI.Label>
            {/snippet}
          </Label>
          {@render control(props)}
        {/snippet}
      </Control>
      {#if description}
        <Description>
          {#snippet child({ props })}
            <FieldUI.Description {...props}>{description}</FieldUI.Description>
          {/snippet}
        </Description>
      {/if}
      <FieldErrors class="text-sm text-destructive empty:hidden" />
    </FieldUI.Field>
  {/snippet}
</Field>
