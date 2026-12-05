<script lang="ts">
  import type { Thing } from "schema-dts";
  import { jsonLdScript } from "./structured-data.ts";

  /** Structured data for search engines, built with the helpers in `structured-data.ts`. */
  let { items }: { items: Thing[] } = $props();
</script>

<svelte:head>
  <!-- eslint-disable-next-line svelte/no-at-html-tags -- escaped by jsonLdScript -->
  {@html jsonLdScript(items)}
</svelte:head>
