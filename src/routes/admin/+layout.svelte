<script lang="ts">
  import { Toaster } from "#lib/components/ui/sonner/index.ts";
  import type { LayoutProps } from "./$types";

  let { children }: LayoutProps = $props();
</script>

{@render children()}
<Toaster />
