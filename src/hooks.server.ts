import type { Handle, HandleServerError } from "@sveltejs/kit/hooks";
import { sequence } from "@sveltejs/kit/hooks";
import { building } from "$app/env";
import { svelteKitHandler } from "better-auth/svelte-kit";
import { auth } from "#lib/server/auth.ts";
import { logger } from "#lib/server/logger.ts";
import { requestContext } from "#lib/server/http/request-context.ts";
import { securityHeaders } from "#lib/server/http/security-headers.ts";

const betterAuth: Handle = async ({ event, resolve }) => {
  // Only staff log in, so public pages skip the session lookup (one less DB query per page view).
  if (event.url.pathname.startsWith("/admin")) {
    const session = await auth.api.getSession({ headers: event.request.headers });

    if (session) {
      event.locals.session = session.session;
      event.locals.user = session.user;
    }
  }

  return svelteKitHandler({ event, resolve, auth, building });
};

export const handle = sequence(requestContext, securityHeaders, betterAuth);

export const handleError: HandleServerError = ({ kind, error, event }) => {
  // `app` errors come from `error(...)` and `framework` errors (404, 405…) are safe to show as-is.
  if (kind !== "unknown") return error;

  const log = event.locals.log ?? logger;
  log.error({ err: error, path: event.url.pathname }, "unhandled error");

  return {
    message: "Something went wrong. Please try again.",
    errorId: event.locals.requestId
  };
};
