import { error, redirect } from "@sveltejs/kit";
import type { Handle } from "@sveltejs/kit/hooks";
import { building } from "$app/env";
import { svelteKitHandler } from "better-auth/svelte-kit";
import { auth } from "#lib/server/auth.ts";
import { isStaffRole } from "#lib/permissions.ts";
import {
  ADMIN,
  ADMIN_LOGIN,
  ADMIN_PASSWORD_RESET,
  ADMIN_TWO_FACTOR_SETUP,
  isWithin
} from "#lib/admin-paths.ts";

/**
 * Serves better-auth's `/api/auth/*` endpoints and loads the session for admin pages.
 * Public pages skip the session lookup: only staff log in.
 */
export const authentication: Handle = async ({ event, resolve }) => {
  if (isWithin(event.url.pathname, ADMIN)) {
    const session = await auth.api.getSession({ headers: event.request.headers });

    if (session) {
      event.locals.session = session.session;
      event.locals.user = session.user;
    }
  }

  return svelteKitHandler({ event, resolve, auth, building });
};

/**
 * Every `/admin` page requires a signed-in staff member with 2FA enabled.
 * Runs on page and `__data.json` requests, so it also protects client-side navigation.
 */
export const adminGuard: Handle = async ({ event, resolve }) => {
  // Not `search`: reading it throws on prerendered pages.
  const { pathname } = event.url;
  if (!isWithin(pathname, ADMIN)) return resolve(event);

  const { user } = event.locals;

  if (isWithin(pathname, ADMIN_LOGIN)) {
    // Already fully signed in: skip the login page.
    if (user?.twoFactorEnabled) redirect(303, ADMIN);
    return resolve(event);
  }

  // Open to everyone: it's how a forgotten password gets replaced.
  if (isWithin(pathname, ADMIN_PASSWORD_RESET)) return resolve(event);

  if (!user) {
    const redirectTo = encodeURIComponent(pathname + event.url.search);
    redirect(303, `${ADMIN_LOGIN}?redirectTo=${redirectTo}`);
  }

  if (!isStaffRole(user.role) || user.banned) error(403, "You do not have access to the admin.");

  const onSetupPage = isWithin(pathname, ADMIN_TWO_FACTOR_SETUP);
  if (!user.twoFactorEnabled && !onSetupPage) redirect(303, ADMIN_TWO_FACTOR_SETUP);
  // Enrolled already: setting up again would fail, so go to the dashboard.
  if (user.twoFactorEnabled && onSetupPage) redirect(303, ADMIN);

  return resolve(event);
};
