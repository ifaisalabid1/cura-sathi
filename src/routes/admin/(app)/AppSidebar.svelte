<script lang="ts">
  import type { Component } from "svelte";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import type { ResolvedPathname } from "$app/types";
  import ChevronsUpDownIcon from "@lucide/svelte/icons/chevrons-up-down";
  import CircleQuestionMarkIcon from "@lucide/svelte/icons/circle-question-mark";
  import HistoryIcon from "@lucide/svelte/icons/history";
  import HospitalIcon from "@lucide/svelte/icons/hospital";
  import ImagesIcon from "@lucide/svelte/icons/images";
  import InboxIcon from "@lucide/svelte/icons/inbox";
  import LayoutDashboardIcon from "@lucide/svelte/icons/layout-dashboard";
  import LogOutIcon from "@lucide/svelte/icons/log-out";
  import MapPinIcon from "@lucide/svelte/icons/map-pin";
  import MessageSquareQuoteIcon from "@lucide/svelte/icons/message-square-quote";
  import NewspaperIcon from "@lucide/svelte/icons/newspaper";
  import SignpostIcon from "@lucide/svelte/icons/signpost";
  import StethoscopeIcon from "@lucide/svelte/icons/stethoscope";
  import SyringeIcon from "@lucide/svelte/icons/syringe";
  import UserRoundIcon from "@lucide/svelte/icons/user-round";
  import UsersIcon from "@lucide/svelte/icons/users";
  import { toast } from "svelte-sonner";
  import { isWithin } from "#lib/admin-paths.ts";
  import { authClient, authErrorMessage } from "#lib/auth-client.ts";
  import * as Avatar from "#lib/components/ui/avatar/index.ts";
  import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.ts";
  import * as Sidebar from "#lib/components/ui/sidebar/index.ts";
  import { can, isStaffRole, ROLE_LABELS, type Permissions } from "#lib/permissions.ts";

  type User = { name: string; email: string; role: string | null };

  type NavItem = {
    label: string;
    /** From `resolve()`, which checks the path against the app's routes. */
    href: ResolvedPathname;
    icon: Component;
    /** Shown only to roles with these permissions. Pages check again on the server. */
    permissions?: Permissions;
    /** Active only on this exact path, not the pages below it. */
    exact?: boolean;
  };

  type NavGroup = { label?: string; items: NavItem[] };

  let { user }: { user: User } = $props();

  const nav: NavGroup[] = [
    {
      items: [
        { label: "Dashboard", href: resolve("admin"), icon: LayoutDashboardIcon, exact: true },
        {
          label: "Enquiries",
          href: resolve("admin/enquiries"),
          icon: InboxIcon,
          permissions: { enquiry: ["read"] }
        }
      ]
    },
    {
      label: "Catalogue",
      items: [
        {
          label: "Specialities",
          href: resolve("admin/specialities"),
          icon: StethoscopeIcon,
          permissions: { catalogue: ["update"] }
        },
        {
          label: "Treatments",
          href: resolve("admin/treatments"),
          icon: SyringeIcon,
          permissions: { catalogue: ["update"] }
        },
        {
          label: "Cities",
          href: resolve("admin/cities"),
          icon: MapPinIcon,
          permissions: { catalogue: ["update"] }
        },
        {
          label: "Hospitals",
          href: resolve("admin/hospitals"),
          icon: HospitalIcon,
          permissions: { catalogue: ["update"] }
        },
        {
          label: "Doctors",
          href: resolve("admin/doctors"),
          icon: UserRoundIcon,
          permissions: { catalogue: ["update"] }
        }
      ]
    },
    {
      label: "Content",
      items: [
        {
          label: "Blog",
          href: resolve("admin/blog"),
          icon: NewspaperIcon,
          permissions: { content: ["update"] }
        },
        {
          label: "FAQs",
          href: resolve("admin/faqs"),
          icon: CircleQuestionMarkIcon,
          permissions: { content: ["update"] }
        },
        {
          label: "Testimonials",
          href: resolve("admin/testimonials"),
          icon: MessageSquareQuoteIcon,
          permissions: { content: ["update"] }
        },
        {
          label: "Media",
          href: resolve("admin/media"),
          icon: ImagesIcon,
          permissions: { media: ["upload"], content: ["update"] }
        }
      ]
    },
    {
      label: "Site",
      items: [
        {
          label: "Staff",
          href: resolve("admin/staff"),
          icon: UsersIcon,
          permissions: { user: ["list"] }
        },
        {
          label: "Redirects",
          href: resolve("admin/redirects"),
          icon: SignpostIcon,
          permissions: { redirect: ["manage"] }
        },
        {
          label: "Audit log",
          href: resolve("admin/audit-log"),
          icon: HistoryIcon,
          permissions: { auditLog: ["read"] }
        }
      ]
    }
  ];

  /** The items this user may open, without groups left empty. */
  const visibleNav = $derived(
    nav
      .map((group) => ({
        ...group,
        items: group.items.filter((item) => !item.permissions || can(user.role, item.permissions))
      }))
      .filter((group) => group.items.length > 0)
  );

  const initials = $derived(
    user.name
      .split(/\s+/)
      .slice(0, 2)
      .map((word) => word[0]?.toUpperCase())
      .join("")
  );

  function isActive(item: NavItem): boolean {
    const { pathname } = page.url;
    return item.exact ? pathname === item.href : isWithin(pathname, item.href);
  }

  async function signOut() {
    const { error } = await authClient.signOut();
    if (error) {
      toast.error(authErrorMessage(error));
      return;
    }

    await goto(resolve("admin/login"));
  }
</script>

<Sidebar.Root>
  <Sidebar.Header>
    <Sidebar.Menu>
      <Sidebar.MenuItem>
        <Sidebar.MenuButton size="lg">
          {#snippet child({ props })}
            <a href={resolve("admin")} {...props}>
              <span class="font-semibold">Bondhu Care</span>
            </a>
          {/snippet}
        </Sidebar.MenuButton>
      </Sidebar.MenuItem>
    </Sidebar.Menu>
  </Sidebar.Header>

  <Sidebar.Content>
    {#each visibleNav as group (group.label)}
      <Sidebar.Group>
        {#if group.label}
          <Sidebar.GroupLabel>{group.label}</Sidebar.GroupLabel>
        {/if}
        <Sidebar.GroupContent>
          <Sidebar.Menu>
            {#each group.items as item (item.href)}
              <Sidebar.MenuItem>
                <Sidebar.MenuButton isActive={isActive(item)}>
                  {#snippet child({ props })}
                    <a href={item.href} {...props}>
                      <item.icon />
                      <span>{item.label}</span>
                    </a>
                  {/snippet}
                </Sidebar.MenuButton>
              </Sidebar.MenuItem>
            {/each}
          </Sidebar.Menu>
        </Sidebar.GroupContent>
      </Sidebar.Group>
    {/each}
  </Sidebar.Content>

  <Sidebar.Footer>
    <Sidebar.Menu>
      <Sidebar.MenuItem>
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            {#snippet child({ props })}
              <Sidebar.MenuButton size="lg" {...props}>
                <Avatar.Root>
                  <Avatar.Fallback>{initials}</Avatar.Fallback>
                </Avatar.Root>
                <span class="grid flex-1 text-left text-sm leading-tight">
                  <span class="truncate font-medium">{user.name}</span>
                  <span class="truncate text-xs text-muted-foreground">
                    {isStaffRole(user.role) ? ROLE_LABELS[user.role] : user.email}
                  </span>
                </span>
                <ChevronsUpDownIcon class="ms-auto" />
              </Sidebar.MenuButton>
            {/snippet}
          </DropdownMenu.Trigger>
          <DropdownMenu.Content
            side="top"
            align="start"
            class="w-(--bits-dropdown-menu-anchor-width)"
          >
            <DropdownMenu.Group>
              <DropdownMenu.Label class="truncate font-normal text-muted-foreground">
                {user.email}
              </DropdownMenu.Label>
            </DropdownMenu.Group>
            <DropdownMenu.Separator />
            <DropdownMenu.Group>
              <DropdownMenu.Item onSelect={signOut}>
                <LogOutIcon />
                Sign out
              </DropdownMenu.Item>
            </DropdownMenu.Group>
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      </Sidebar.MenuItem>
    </Sidebar.Menu>
  </Sidebar.Footer>
</Sidebar.Root>
