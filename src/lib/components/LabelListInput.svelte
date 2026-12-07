<script lang="ts">
  import type { ControlAttrs } from "formsnap";
  import XIcon from "@lucide/svelte/icons/x";
  import { Badge } from "#lib/components/ui/badge/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";

  type Props = ControlAttrs & {
    /** The labels so far, e.g. `["JCI", "NABH"]`. */
    value: string[] | undefined;
    /** Offered as the user types. */
    suggestions?: string[];
    maxItems: number;
    maxLength: number;
  };

  let { value = $bindable(), suggestions = [], maxItems, maxLength, ...control }: Props = $props();

  const labels = $derived(value ?? []);
  const unused = $derived(suggestions.filter((label) => !labels.includes(label)));

  /** What's being typed, before it becomes a label. */
  let draft = $state("");
  /** Why the typed text wasn't added. */
  let hint = $state("");

  /** Adds the typed text, if it's one the server would accept. */
  function add() {
    const typed = draft.trim();
    if (!typed) return;
    // "nabh" becomes "NABH" when it's one of the suggestions.
    const label = suggestions.find((known) => known.toLowerCase() === typed.toLowerCase()) ?? typed;

    if (label.length < 2) {
      hint = "Use at least 2 characters.";
    } else if (labels.some((existing) => existing.toLowerCase() === label.toLowerCase())) {
      hint = `${label} is already added.`;
    } else if (labels.length >= maxItems) {
      hint = `You can add up to ${maxItems}.`;
    } else {
      value = [...labels, label];
      draft = "";
      hint = "";
    }
  }

  function remove(label: string) {
    value = labels.filter((existing) => existing !== label);
  }

  function onkeydown(event: KeyboardEvent) {
    // Enter would submit the page's form: here it adds the label instead.
    if (event.key === "Enter" || event.key === ",") {
      event.preventDefault();
      add();
    } else if (event.key === "Backspace" && !draft && labels.length > 0) {
      value = labels.slice(0, -1);
    }
  }
</script>

<div class="flex flex-col gap-2">
  {#if labels.length > 0}
    <ul class="flex flex-wrap gap-1.5">
      {#each labels as label (label)}
        <li>
          <Badge variant="secondary" class="h-6 gap-1 pr-1">
            {label}
            <button
              type="button"
              class="rounded-sm opacity-60 outline-none hover:opacity-100 focus-visible:ring-2 focus-visible:ring-ring"
              aria-label="Remove {label}"
              onclick={() => remove(label)}
            >
              <XIcon class="size-3" />
            </button>
          </Badge>
        </li>
      {/each}
    </ul>
  {/if}
  <!-- No `name`: the labels post with the form's JSON, not this text. -->
  <Input
    {...control}
    name={undefined}
    bind:value={draft}
    list="{control.id}-suggestions"
    maxlength={maxLength}
    autocomplete="off"
    {onkeydown}
    onblur={add}
  />
  <datalist id="{control.id}-suggestions">
    {#each unused as label (label)}
      <option value={label}></option>
    {/each}
  </datalist>
  {#if hint}
    <p class="text-sm text-muted-foreground" aria-live="polite">{hint}</p>
  {/if}
</div>
