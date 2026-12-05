<script lang="ts">
  import type { HTMLSelectAttributes } from "svelte/elements";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";

  type Props = Omit<HTMLSelectAttributes, "value" | "size"> & {
    /** `null` (or not set yet) when nothing is chosen. */
    value: string | null | undefined;
    options: { value: string; label: string }[];
    /** The label of the "nothing chosen" option, e.g. "None". */
    emptyLabel: string;
  };

  let { value = $bindable(), options, emptyLabel, ...restProps }: Props = $props();
</script>

<!-- A select can't hold `null`: "" stands in for it. -->
<NativeSelect.Root
  {...restProps}
  bind:value={() => value ?? "", (next) => (value = next || null)}
  class="w-full"
>
  <NativeSelect.Option value="">{emptyLabel}</NativeSelect.Option>
  {#each options as option (option.value)}
    <NativeSelect.Option value={option.value}>{option.label}</NativeSelect.Option>
  {/each}
</NativeSelect.Root>
