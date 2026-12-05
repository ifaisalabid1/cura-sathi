import { error } from "@sveltejs/kit";
import { SIDEBAR_COOKIE_NAME } from "#lib/components/ui/sidebar/constants.ts";
import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = ({ locals, cookies }) => {
  const { user } = locals;
  // The admin guard already turned away anyone signed out; this narrows the type.
  if (!user) error(401, "Please sign in.");

  return {
    user: { id: user.id, name: user.name, email: user.email, role: user.role ?? null },
    // The sidebar stores its open state in this cookie: reopen it the way it was left.
    sidebarOpen: cookies.get(SIDEBAR_COOKIE_NAME) !== "false"
  };
};
