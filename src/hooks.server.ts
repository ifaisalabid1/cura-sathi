import type { HandleServerError } from "@sveltejs/kit/hooks";
import { sequence } from "@sveltejs/kit/hooks";
import { logger } from "#lib/server/logger.ts";
import { adminGuard, authentication } from "#lib/server/http/authentication.ts";
import { requestContext } from "#lib/server/http/request-context.ts";
import { securityHeaders } from "#lib/server/http/security-headers.ts";

export const handle = sequence(requestContext, securityHeaders, authentication, adminGuard);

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
