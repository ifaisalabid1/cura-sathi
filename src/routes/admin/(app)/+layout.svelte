<script lang="ts">
  import * as Sidebar from "#lib/components/ui/sidebar/index.ts";
  import AppSidebar from "./AppSidebar.svelte";
  import type { LayoutProps } from "./$types";

  let { data, children }: LayoutProps = $props();
</script>

<Sidebar.Provider open={data.sidebarOpen}>
  <AppSidebar user={data.user} />
  <!-- `min-w-0` lets wide content, such as tables, scroll inside the page instead of widening it. -->
  <Sidebar.Inset class="min-w-0">
    <header class="flex h-14 shrink-0 items-center gap-2 border-b px-4">
      <Sidebar.Trigger class="-ms-1" />
    </header>
    <main class="flex flex-1 flex-col gap-6 p-4 md:p-6">
      {@render children()}
    </main>
  </Sidebar.Inset>
</Sidebar.Provider>
