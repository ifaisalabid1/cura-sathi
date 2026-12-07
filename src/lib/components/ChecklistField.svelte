<script lang="ts" generics="T extends Record<string, unknown>, U extends FormPath<T>">
  import { Control, Description, FieldErrors, Fieldset, Label, Legend } from "formsnap";
  import type { FormPath, SuperForm } from "sveltekit-superforms";
  import { Checkbox } from "#lib/components/ui/checkbox/index.ts";
  import * as FieldUI from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import type { SelectOption } from "#lib/publishing.ts";

  type Props = {
    form: SuperForm<T>;
    name: U;
    legend: string;
    description?: string;
    /** Options with a `group` must come sorted by it: each run becomes one heading. */
    options: SelectOption[];
    /** The chosen values, in the order they were picked. */
    value: string[] | undefined;
  };

  let { form, name, legend, description, options, value = $bindable() }: Props = $props();

  /** Long lists get a filter box. */
  const FILTER_FROM = 10;

  let filter = $state("");

  const chosen = $derived(value ?? []);

  /** The options matching the filter, under their group headings. */
  const groups = $derived.by(() => {
    const term = filter.trim().toLowerCase();
    const result: { heading: string; options: SelectOption[] }[] = [];

    for (const option of options) {
      if (term && !`${option.label} ${option.group ?? ""}`.toLowerCase().includes(term)) continue;

      const heading = option.group ?? "";
      const last = result.at(-1);
      if (last?.heading === heading) last.options.push(option);
      else result.push({ heading, options: [option] });
    }

    return result;
  });

  /** Enter would submit the page's form: the filter already applies as you type. */
  function keepFormOpen(event: KeyboardEvent) {
    if (event.key === "Enter") event.preventDefault();
  }

  function toggle(id: string, checked: boolean) {
    value = checked ? [...chosen, id] : chosen.filter((existing) => existing !== id);
  }
</script>

<!-- Formsnap names the group and links each box to the hint and errors; shadcn styles it. -->
<Fieldset {form} {name}>
  {#snippet child({ props, errors })}
    <FieldUI.Set {...props} class="gap-3" data-invalid={errors.length > 0 || undefined}>
      <Legend>
        {#snippet child({ props: legendProps })}
          <FieldUI.Legend {...legendProps} variant="label" class="mb-0">{legend}</FieldUI.Legend>
        {/snippet}
      </Legend>
      {#if description}
        <Description>
          {#snippet child({ props: descriptionProps })}
            <FieldUI.Description {...descriptionProps}>{description}</FieldUI.Description>
          {/snippet}
        </Description>
      {/if}

      <div class="flex flex-wrap items-center gap-3">
        {#if options.length >= FILTER_FROM}
          <Input
            type="search"
            bind:value={filter}
            placeholder="Filter"
            aria-label="Filter {legend.toLowerCase()}"
            autocomplete="off"
            class="max-w-64"
            onkeydown={keepFormOpen}
          />
        {/if}
        <span class="text-sm text-muted-foreground">
          {chosen.length} of {options.length} selected
        </span>
      </div>

      <div class="max-h-80 overflow-y-auto rounded-md border p-3">
        {#each groups as group (group.heading)}
          <div class="not-first:mt-4">
            {#if group.heading}
              <p class="mb-2 text-xs font-medium text-muted-foreground">{group.heading}</p>
            {/if}
            <ul class="grid gap-2 sm:grid-cols-2">
              {#each group.options as option (option.value)}
                <li>
                  <Control>
                    {#snippet children({ props: controlProps })}
                      <div class="flex items-center gap-2">
                        <Checkbox
                          {...controlProps}
                          value={option.value}
                          checked={chosen.includes(option.value)}
                          onCheckedChange={(checked: boolean) => toggle(option.value, checked)}
                        />
                        <Label>
                          {#snippet child({ props: labelProps })}
                            <FieldUI.Label {...labelProps} class="font-normal">
                              {option.label}
                            </FieldUI.Label>
                          {/snippet}
                        </Label>
                      </div>
                    {/snippet}
                  </Control>
                </li>
              {/each}
            </ul>
          </div>
        {:else}
          <p class="text-sm text-muted-foreground">
            {options.length === 0 ? "Nothing to choose from yet." : "Nothing matches the filter."}
          </p>
        {/each}
      </div>

      <FieldErrors class="text-sm text-destructive empty:hidden" />
    </FieldUI.Set>
  {/snippet}
</Fieldset>
