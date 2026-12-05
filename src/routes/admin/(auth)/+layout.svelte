<script lang="ts">
  import type { LayoutProps } from "./$types";

  let { children }: LayoutProps = $props();
</script>

<main class="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6">
  <p class="text-lg font-semibold">Bondhu Care</p>
  <div class="w-full max-w-sm">
    {@render children()}
  </div>
</main>
