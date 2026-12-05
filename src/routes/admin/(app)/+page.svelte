<script lang="ts">
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Dashboard | Bondhu Care admin</title>
</svelte:head>

<h1 class="text-2xl font-semibold">Welcome, {data.user.name}</h1>
