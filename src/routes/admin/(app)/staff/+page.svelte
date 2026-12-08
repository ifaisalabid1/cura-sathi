<script lang="ts">
  import { resolve } from "$app/paths";
  import UserRoundPlusIcon from "@lucide/svelte/icons/user-round-plus";
  import UsersIcon from "@lucide/svelte/icons/users";
  import ListFilters from "#lib/components/ListFilters.svelte";
  import ListPagination from "#lib/components/ListPagination.svelte";
  import { Badge } from "#lib/components/ui/badge/index.ts";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Empty from "#lib/components/ui/empty/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as Table from "#lib/components/ui/table/index.ts";
  import { formatDateTime } from "#lib/format.ts";
  import { isStaffRole, ROLE_LABELS } from "#lib/permissions.ts";
  import StaffStatusBadge from "./StaffStatusBadge.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const filtered = $derived(Boolean(data.query.q));
</script>

<svelte:head>
  <title>Staff | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-2">
  <div>
    <h1 class="text-2xl font-semibold">Staff</h1>
    <p class="text-sm text-muted-foreground">
      Everyone who can sign in to the admin, and what their role lets them do.
    </p>
  </div>
  <Button href={resolve("admin/staff/new")}>
    <UserRoundPlusIcon data-icon="inline-start" />
    Invite someone
  </Button>
</div>

<ListFilters>
  <Input
    type="search"
    name="q"
    value={data.query.q}
    placeholder="Name or email"
    aria-label="Search staff"
    class="w-full sm:w-72"
  />
  <Button type="submit" variant="secondary">Search</Button>
  {#if filtered}
    <Button variant="ghost" href={resolve("admin/staff")}>Clear</Button>
  {/if}
</ListFilters>

{#if data.staff.items.length === 0}
  <Empty.Root class="border">
    <Empty.Header>
      <Empty.Media variant="icon">
        <UsersIcon />
      </Empty.Media>
      <Empty.Title>No matching staff</Empty.Title>
      <Empty.Description>Try a different search, or clear it.</Empty.Description>
    </Empty.Header>
  </Empty.Root>
{:else}
  <div class="rounded-md border">
    <Table.Root>
      <Table.Header>
        <Table.Row>
          <Table.Head>Name</Table.Head>
          <Table.Head>Email</Table.Head>
          <Table.Head>Role</Table.Head>
          <Table.Head>Status</Table.Head>
          <Table.Head>Two-factor</Table.Head>
          <Table.Head>Added</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each data.staff.items as person (person.id)}
          <Table.Row>
            <Table.Cell>
              <a
                href={resolve("/admin/(app)/staff/[id]", { id: person.id })}
                class="font-medium underline-offset-4 hover:underline"
              >
                {person.name}
              </a>
              {#if person.id === data.user.id}
                <Badge variant="outline" class="ms-1">You</Badge>
              {/if}
            </Table.Cell>
            <Table.Cell class="text-muted-foreground">{person.email}</Table.Cell>
            <Table.Cell>{isStaffRole(person.role) ? ROLE_LABELS[person.role] : "None"}</Table.Cell>
            <Table.Cell>
              <StaffStatusBadge banned={person.banned} hasPassword={person.hasPassword} />
            </Table.Cell>
            <Table.Cell class={person.twoFactorEnabled ? "" : "text-muted-foreground"}>
              {person.twoFactorEnabled ? "On" : "Not set up"}
            </Table.Cell>
            <Table.Cell class="text-muted-foreground">
              {formatDateTime(person.createdAt)}
            </Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Root>
  </div>
  <ListPagination total={data.staff.total} page={data.staff.page} pageSize={data.staff.pageSize} />
{/if}
